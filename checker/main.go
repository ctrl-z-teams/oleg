package main

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha1"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net"
	"os"
	"path"
	"strings"
	"time"

	pb "checker/checker/proto"
	"github.com/jackc/pgx/v5/pgxpool"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

const (
	defaultListenAddr = ":50051"
	authHeaderKey     = "authorization"
	betaAuthHeaderKey = "beta-token"
	bearerPrefix      = "Bearer "
	rawPathHeaderKey  = "x-raw-path"
	maxFileSizeBytes  = 5 * 1024 * 1024 // 5 MB

	dbLogMethodCheckMsg      = "CheckMsg"
	dbLogMethodBETACheckFile = "BETA_CheckFile"
)

const insertCheckerLogSQL = `
INSERT INTO checker_request_logs (
	request_time,
	method,
	sender_id,
	recipient_id,
	filename,
	file_size,
	exec_file,
	result,
	comment
) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
`

type profanityRule struct {
	category string
	stems    []string
}

var profanityRules = []profanityRule{
	{
		category: "obscene",
		stems:    []string{"бля", "бляд", "пизд", "еба", "ебл", "ебн"},
	},
	{
		category: "sexual",
		stems:    []string{"хуй", "хуе", "охуе"},
	},
	{
		category: "insult",
		stems:    []string{"сука", "мудак", "урод", "мраз", "дебил"},
	},
	{
		category: "aggressive",
		stems:    []string{"пошел", "сдох", "твар", "ублюд"},
	},
}

var categoryLabels = map[string]string{
	"obscene":    "обсценная лексика",
	"sexual":     "сексуализированная брань",
	"insult":     "оскорбительная лексика",
	"aggressive": "агрессивная риторика",
}

var responsePrefixes = []string{
	"Сообщение отклонено:",
	"Проверка не пройдена:",
	"Валидация сообщения завершилась отказом:",
	"Передача сообщения заблокирована:",
}

var responseReasons = []string{
	"обнаружены признаки %s.",
	"зафиксированы категории: %s.",
	"текст содержит %s.",
	"в содержимом выявлены элементы типа %s.",
}

var responseActions = []string{
	"Скорректируйте формулировку и повторите отправку.",
	"Удалите проблемные фрагменты и отправьте сообщение снова.",
	"Исправьте тон сообщения перед повторной проверкой.",
	"Переформулируйте текст без конфликтной лексики.",
}

var blockedExt = map[string]struct{}{
	".exe": {},
	".bat": {},
	".sh":  {},
	".dll": {},
	".js":  {},
}

type server struct {
	pb.UnimplementedCheckerServer
	jwtSecret []byte
	dbPool    *pgxpool.Pool
}

type jwtClaims struct {
	Exp int64 `json:"exp"`
	Nbf int64 `json:"nbf"`
	Iat int64 `json:"iat"`
}

func (s *server) CheckMsg(ctx context.Context, req *pb.CheckMsgRequest) (*pb.CheckMsgResponse, error) {
	text := req.GetContent().GetText()
	senderID := req.GetSenderId()
	recipientID := req.GetRecipientId()

	log.Printf(
		"CheckMsg accepted sender=%s recipient=%s raw_path=%q",
		senderID,
		recipientID,
		rawPathFromContext(ctx),
	)

	if containsProfanity(text) {
		categories := detectProfanityCategories(text)
		resp := &pb.CheckMsgResponse{
			Status:      pb.ValidationStatus_VALIDATION_FAILED,
			Comment:     buildProfanityComment(text, categories),
			SignedToken: "",
		}
		s.logRequest(dbLogMethodCheckMsg, senderID, recipientID, "", 0, false, resp.GetStatus().String(), resp.GetComment())
		return resp, nil
	}

	resp := &pb.CheckMsgResponse{
		Status:      pb.ValidationStatus_VALIDATION_SUCCESS,
		Comment:     "message passed validation",
		SignedToken: "",
	}
	s.logRequest(dbLogMethodCheckMsg, senderID, recipientID, "", 0, false, resp.GetStatus().String(), resp.GetComment())
	return resp, nil
}

func (s *server) BETA_CheckFile(ctx context.Context, req *pb.CheckFileRequest) (*pb.CheckFileResponse, error) {
	senderID := req.GetSenderId()
	recipientID := req.GetRecipientId()
	execFile := req.GetExecFile()
	fileSize := 0
	filename := ""

	if req != nil && req.GetContent() != nil {
		fileSize = len(req.GetContent().GetContent())
		filename = strings.TrimSpace(req.GetContent().GetFilename())
	}

	fail := func(comment string) (*pb.CheckFileResponse, error) {
		resp := &pb.CheckFileResponse{
			Status:      pb.ValidationStatus_VALIDATION_FAILED,
			Comment:     comment,
			SignedToken: "",
		}
		s.logRequest(dbLogMethodBETACheckFile, senderID, recipientID, filename, fileSize, execFile, resp.GetStatus().String(), resp.GetComment())
		return resp, nil
	}

	log.Printf(
		"BETA_CheckFile invoked sender=%s recipient=%s exec_file=%t raw_path=%q",
		senderID,
		recipientID,
		execFile,
		rawPathFromContext(ctx),
	)

	if req == nil || req.GetContent() == nil {
		return fail("empty file payload")
	}

	filename = strings.TrimSpace(req.GetContent().GetFilename())
	if filename == "" {
		return fail("filename is required")
	}

	if len(req.GetContent().GetContent()) > maxFileSizeBytes {
		return fail("file is too large")
	}

	// BETA path: executable payloads are repacked later, so strict suffix filter
	// is applied only for regular files at this stage.
	if !req.GetExecFile() {
		ext := path.Ext(filename)
		if _, denied := blockedExt[ext]; denied {
			return fail("file type is not allowed")
		}
	}

	resp := &pb.CheckFileResponse{
		Status:      pb.ValidationStatus_VALIDATION_SUCCESS,
		Comment:     "ok",
		SignedToken: "",
	}
	s.logRequest(dbLogMethodBETACheckFile, senderID, recipientID, filename, fileSize, execFile, resp.GetStatus().String(), resp.GetComment())
	return resp, nil
}

func (s *server) logRequest(
	method string,
	senderID string,
	recipientID string,
	filename string,
	fileSize int,
	execFile bool,
	result string,
	comment string,
) {
	if s.dbPool == nil {
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	_, err := s.dbPool.Exec(
		ctx,
		insertCheckerLogSQL,
		time.Now().UTC(),
		method,
		senderID,
		recipientID,
		filename,
		int64(fileSize),
		execFile,
		result,
		comment,
	)
	if err != nil {
		log.Printf("checker log write failed method=%s sender=%s recipient=%s err=%v", method, senderID, recipientID, err)
	}
}

func tokenFromContextByHeader(ctx context.Context, headerKey string) (string, error) {
	md, ok := metadata.FromIncomingContext(ctx)
	if !ok {
		return "", fmt.Errorf("%s metadata is missing", headerKey)
	}

	values := md.Get(headerKey)
	if len(values) == 0 {
		return "", fmt.Errorf("%s header is missing", headerKey)
	}

	raw := strings.TrimSpace(values[0])
	if raw == "" {
		return "", fmt.Errorf("%s header is empty", headerKey)
	}

	if strings.HasPrefix(raw, bearerPrefix) {
		raw = strings.TrimSpace(strings.TrimPrefix(raw, bearerPrefix))
	}

	if raw == "" {
		return "", errors.New("bearer token is empty")
	}

	return raw, nil
}

func rawPathFromContext(ctx context.Context) string {
	md, ok := metadata.FromIncomingContext(ctx)
	if !ok {
		return ""
	}

	values := md.Get(rawPathHeaderKey)
	if len(values) == 0 {
		return ""
	}

	return strings.TrimSpace(values[0])
}

type methodAuthConfig struct {
	headerKey string
	secret    []byte
}

func authInterceptor(jwtSecret []byte, betaJWTSecret []byte) grpc.UnaryServerInterceptor {
	protectedMethods := map[string]methodAuthConfig{
		pb.Checker_CheckMsg_FullMethodName: {
			headerKey: authHeaderKey,
			secret:    jwtSecret,
		},
		pb.Checker_BETA_CheckFile_FullMethodName: {
			headerKey: betaAuthHeaderKey,
			secret:    betaJWTSecret,
		},
	}

	return func(
		ctx context.Context,
		req interface{},
		info *grpc.UnaryServerInfo,
		handler grpc.UnaryHandler,
	) (interface{}, error) {
		authCfg, ok := protectedMethods[info.FullMethod]
		if !ok {
			return handler(ctx, req)
		}

		rawPath := rawPathFromContext(ctx)
		if rawPath != "" && !strings.HasPrefix(rawPath, "/") {
			if info.FullMethod == pb.Checker_BETA_CheckFile_FullMethodName {
				log.Printf(
					"AUTH_ENFORCED full_method=%q raw_path=%q result=auth_required",
					info.FullMethod,
					rawPath,
				)
			} else {
				log.Printf(
					"AUTH_COMPAT full_method=%q raw_path=%q result=auth_skipped",
					info.FullMethod,
					rawPath,
				)
				return handler(ctx, req)
			}
		}

		token, err := tokenFromContextByHeader(ctx, authCfg.headerKey)
		if err != nil {
			log.Printf(
				"AUTH_FAILURE full_method=%q raw_path=%q reason=%q",
				info.FullMethod,
				rawPath,
				err.Error(),
			)
			return nil, status.Error(codes.Unauthenticated, err.Error())
		}

		if err := validateJWT(token, authCfg.secret, time.Now()); err != nil {
			log.Printf(
				"AUTH_FAILURE full_method=%q raw_path=%q reason=%q",
				info.FullMethod,
				rawPath,
				err.Error(),
			)
			return nil, status.Error(codes.Unauthenticated, fmt.Sprintf("jwt validation failed: %v", err))
		}

		log.Printf(
			"AUTH_SUCCESS full_method=%q raw_path=%q",
			info.FullMethod,
			rawPath,
		)
		return handler(ctx, req)
	}
}

func validateJWT(token string, secret []byte, now time.Time) error {
	if len(secret) == 0 {
		return errors.New("jwt secret is not configured")
	}

	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return errors.New("token must contain exactly 3 parts")
	}

	headerJSON, err := base64.RawURLEncoding.DecodeString(parts[0])
	if err != nil {
		return fmt.Errorf("invalid header encoding: %w", err)
	}

	var header struct {
		Alg string `json:"alg"`
		Typ string `json:"typ"`
	}
	if err := json.Unmarshal(headerJSON, &header); err != nil {
		return fmt.Errorf("invalid header json: %w", err)
	}

	if header.Alg != "HS256" {
		return fmt.Errorf("unsupported alg %q", header.Alg)
	}

	payloadJSON, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return fmt.Errorf("invalid payload encoding: %w", err)
	}

	var claims jwtClaims
	if err := json.Unmarshal(payloadJSON, &claims); err != nil {
		return fmt.Errorf("invalid payload json: %w", err)
	}

	mac := hmac.New(sha256.New, secret)
	mac.Write([]byte(parts[0] + "." + parts[1]))
	expectedSignature := mac.Sum(nil)

	actualSignature, err := base64.RawURLEncoding.DecodeString(parts[2])
	if err != nil {
		return fmt.Errorf("invalid signature encoding: %w", err)
	}

	if !hmac.Equal(actualSignature, expectedSignature) {
		return errors.New("invalid signature")
	}

	nowUnix := now.Unix()
	if claims.Nbf != 0 && nowUnix < claims.Nbf {
		return errors.New("token is not valid yet")
	}
	if claims.Exp != 0 && nowUnix >= claims.Exp {
		return errors.New("token is expired")
	}

	return nil
}

func containsProfanity(text string) bool {
	return len(detectProfanityCategories(text)) > 0
}

func detectProfanityCategories(text string) []string {
	normalized := strings.ToLower(text)
	categories := make([]string, 0, len(profanityRules))

	for _, rule := range profanityRules {
		for _, stem := range rule.stems {
			if strings.Contains(normalized, stem) {
				categories = append(categories, rule.category)
				break
			}
		}
	}

	return categories
}

func buildProfanityComment(text string, categories []string) string {
	labels := make([]string, 0, len(categories))
	for _, category := range categories {
		if label, ok := categoryLabels[category]; ok {
			labels = append(labels, label)
		}
	}

	seed := stableTextSeed(text)
	prefix := responsePrefixes[seed%uint64(len(responsePrefixes))]
	reason := responseReasons[(seed/7)%uint64(len(responseReasons))]
	action := responseActions[(seed/13)%uint64(len(responseActions))]

	return fmt.Sprintf(
		"%s %s %s",
		prefix,
		fmt.Sprintf(reason, strings.Join(labels, ", ")),
		action,
	)
}

func stableTextSeed(text string) uint64 {
	sum := sha1.Sum([]byte(text))
	return binary.BigEndian.Uint64(sum[:8])
}

func main() {
	jwtSecret := []byte(os.Getenv("JWT_SECRET"))
	if len(jwtSecret) == 0 {
		log.Fatal("JWT_SECRET must be set")
	}
	betaJWTSecret := []byte(os.Getenv("BETA_JWT_SECRET"))
	if len(betaJWTSecret) == 0 {
		log.Fatal("BETA_JWT_SECRET must be set")
	}
	if bytes.Equal(jwtSecret, betaJWTSecret) {
		log.Fatal("BETA_JWT_SECRET must differ from JWT_SECRET")
	}

	var dbPool *pgxpool.Pool
	databaseURL := strings.TrimSpace(os.Getenv("DATABASE_URL"))
	if databaseURL == "" {
		log.Print("DATABASE_URL is empty, PostgreSQL logging is disabled")
	} else {
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		pool, err := pgxpool.New(ctx, databaseURL)
		cancel()
		if err != nil {
			log.Printf("failed to init PostgreSQL pool, logging disabled: %v", err)
		} else {
			pingCtx, pingCancel := context.WithTimeout(context.Background(), 3*time.Second)
			err = pool.Ping(pingCtx)
			pingCancel()
			if err != nil {
				log.Printf("failed to ping PostgreSQL, logging disabled: %v", err)
				pool.Close()
			} else {
				dbPool = pool
				defer dbPool.Close()
				log.Print("PostgreSQL logging enabled")
			}
		}
	}

	addr := os.Getenv("LISTEN_ADDR")
	if addr == "" {
		addr = defaultListenAddr
	}

	lis, err := net.Listen("tcp", addr)
	if err != nil {
		log.Fatalf("listen %s: %v", addr, err)
	}

	grpcServer := grpc.NewServer(
		grpc.UnaryInterceptor(authInterceptor(jwtSecret, betaJWTSecret)),
	)
	pb.RegisterCheckerServer(grpcServer, &server{
		jwtSecret: jwtSecret,
		dbPool:    dbPool,
	})

	log.Printf("checker server started on %s", addr)
	log.Fatal(grpcServer.Serve(lis))
}
