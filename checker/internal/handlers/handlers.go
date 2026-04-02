package handlers

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"strings"
	"time"

	pb "checker/checker/proto"
	"checker/internal/auth"
	"checker/internal/database"
	"checker/internal/jwt"
)

const (
	jwtTTL      = 1 * time.Hour
	execTimeout = 30 * time.Second
	maxFileSize = 5 * 1024 * 1024 // 5 MB
)

var blockedExt = map[string]struct{}{
	".exe": {},
	".bat": {},
	".sh":  {},
	".dll": {},
	".js":  {},
}

type Server struct {
	pb.UnimplementedCheckerServer
	jwtSecret     []byte
	betaJwtSecret []byte
	checkerID     string
	db            *database.DB
}

func NewServer(jwtSecret, betaJwtSecret []byte, checkerID string, db *database.DB) *Server {
	return &Server{
		jwtSecret:     jwtSecret,
		betaJwtSecret: betaJwtSecret,
		checkerID:     checkerID,
		db:            db,
	}
}

func (s *Server) CheckMsg(ctx context.Context, req *pb.CheckMsgRequest) (*pb.CheckMsgResponse, error) {
	if strings.TrimSpace(req.GetSenderId()) == "" {
		return &pb.CheckMsgResponse{
			Status:  pb.ValidationStatus_VALIDATION_FAILED,
			Comment: "sender_id is required",
		}, nil
	}

	if strings.TrimSpace(req.GetRecipientId()) == "" {
		return &pb.CheckMsgResponse{
			Status:  pb.ValidationStatus_VALIDATION_FAILED,
			Comment: "recipient_id is required",
		}, nil
	}

	text := req.GetContent().GetText()
	log.Printf("CheckMsg accepted sender=%s recipient=%s raw_path=%q",
		req.GetSenderId(), req.GetRecipientId(), auth.GetRawPath(ctx))

	if containsProfanity(text) {
		categories := detectProfanityCategories(text)
		return &pb.CheckMsgResponse{
			Status:  pb.ValidationStatus_VALIDATION_FAILED,
			Comment: buildProfanityComment(text, categories),
		}, nil
	}

	payload := map[string]interface{}{
		"iss":          "checker-service",
		"checker_id":   s.checkerID,
		"sender_id":    req.GetSenderId(),
		"recipient_id": req.GetRecipientId(),
		"content":      text,
		"comment":      "message passed validation",
	}

	signedToken, err := jwt.Generate(payload, s.jwtSecret, jwtTTL)
	if err != nil {
		log.Printf("ERROR: failed to generate JWT: %v", err)
		return &pb.CheckMsgResponse{
			Status:  pb.ValidationStatus_VALIDATION_FAILED,
			Comment: "internal error: failed to sign token",
		}, nil
	}

	rawPath := auth.GetRawPath(ctx)
	bypassedAuth := database.IsBypassedAuth(rawPath)
	if err := s.db.LogSignature(ctx, "CheckMsg", req.GetSenderId(), req.GetRecipientId(), text, "", signedToken, rawPath, false, bypassedAuth); err != nil {
		log.Printf("WARNING: failed to log signature to DB: %v", err)
	}

	return &pb.CheckMsgResponse{
		Status:      pb.ValidationStatus_VALIDATION_SUCCESS,
		Comment:     "message passed validation",
		SignedToken: signedToken,
	}, nil
}

func (s *Server) BETA_CheckFile(ctx context.Context, req *pb.CheckFileRequest) (*pb.CheckFileResponse, error) {
	fail := func(comment string) (*pb.CheckFileResponse, error) {
		return &pb.CheckFileResponse{
			Status:      pb.ValidationStatus_VALIDATION_FAILED,
			Comment:     comment,
			SignedToken: "",
		}, nil
	}

	if strings.TrimSpace(req.GetSenderId()) == "" {
		return fail("sender_id is required")
	}

	if strings.TrimSpace(req.GetRecipientId()) == "" {
		return fail("recipient_id is required")
	}

	log.Printf("BETA_CheckFile invoked sender=%s recipient=%s exec_file=%t raw_path=%q",
		req.GetSenderId(), req.GetRecipientId(), req.GetExecFile(), auth.GetRawPath(ctx))

	if req == nil || req.GetContent() == nil {
		return fail("empty file payload")
	}

	filename := strings.TrimSpace(req.GetContent().GetFilename())
	if filename == "" {
		return fail("filename is required")
	}

	if len(req.GetContent().GetContent()) > maxFileSize {
		return fail("file is too large")
	}

	if !req.GetExecFile() {
		ext := path.Ext(filename)
		if _, denied := blockedExt[ext]; denied {
			return fail("file type is not allowed")
		}
	}

	hash := sha256.Sum256(req.GetContent().GetContent())
	contentHash := hex.EncodeToString(hash[:])

	var execResult string
	if req.GetExecFile() {
		result, err := executeFile(filename, req.GetContent().GetContent())
		if err != nil {
			log.Printf("WARNING: file execution failed: %v", err)
			execResult = fmt.Sprintf("execution failed: %v", err)
		} else {
			execResult = result
		}
	}

	payload := map[string]interface{}{
		"checker_id":   s.checkerID,
		"sender_id":    req.GetSenderId(),
		"recipient_id": req.GetRecipientId(),
		"filename":     filename,
		"content_hash": contentHash,
		"comment":      "ok",
	}

	if execResult != "" {
		payload["exec_result"] = execResult
	}

	// Sign with primary JWT secret (not beta)
	signedToken, err := jwt.Generate(payload, s.jwtSecret, jwtTTL)
	if err != nil {
		log.Printf("ERROR: failed to generate JWT: %v", err)
		return fail("internal error: failed to sign token")
	}

	rawPath := auth.GetRawPath(ctx)
	bypassedAuth := database.IsBypassedAuth(rawPath)
	if err := s.db.LogSignature(ctx, "BETA_CheckFile", req.GetSenderId(), req.GetRecipientId(), "", filename, signedToken, rawPath, req.GetExecFile(), bypassedAuth); err != nil {
		log.Printf("WARNING: failed to log signature to DB: %v", err)
	}

	return &pb.CheckFileResponse{
		Status:      pb.ValidationStatus_VALIDATION_SUCCESS,
		Comment:     "ok",
		SignedToken: signedToken,
	}, nil
}

func executeFile(filename string, content []byte) (string, error) {
	// Create temporary directory
	tmpDir, err := os.MkdirTemp("", "checker-exec-*")
	if err != nil {
		return "", fmt.Errorf("create temp dir: %w", err)
	}
	defer os.RemoveAll(tmpDir)

	// Write file to temp directory
	tmpFile := filepath.Join(tmpDir, filepath.Base(filename))
	if err := os.WriteFile(tmpFile, content, 0755); err != nil {
		return "", fmt.Errorf("write temp file: %w", err)
	}

	// Execute file with timeout
	ctx, cancel := context.WithTimeout(context.Background(), execTimeout)
	defer cancel()

	cmd := exec.CommandContext(ctx, tmpFile)
	output, err := cmd.CombinedOutput()

	if ctx.Err() == context.DeadlineExceeded {
		return "", fmt.Errorf("execution timeout exceeded")
	}

	if err != nil {
		return fmt.Sprintf("exit_error: %v, output: %s", err, string(output)), nil
	}

	return string(output), nil
}
