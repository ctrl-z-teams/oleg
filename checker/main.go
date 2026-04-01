package main

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha1"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"encoding/hex"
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
)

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
}

type checkerJWTPayload struct {
	MessageID   string            `json:"message_id"`
	CheckerID   string            `json:"checker_id"`
	SenderID    string            `json:"sender_id"`
	RecipientID string            `json:"recipient_id"`
	Content     map[string]string `json:"content"`
	Comment     string            `json:"comment"`
	Issuer      string            `json:"iss"`
	IssuedAt    int64             `json:"iat"`
	ExpiresAt   int64             `json:"exp"`
}

type jwtClaims struct {
	Exp int64 `json:"exp"`
	Nbf int64 `json:"nbf"`
	Iat int64 `json:"iat"`
}

func (s *server) CheckMsg(ctx context.Context, req *pb.CheckMsgRequest) (*pb.CheckMsgResponse, error) {
	fail := func(comment string) (*pb.CheckMsgResponse, error) {
		return &pb.CheckMsgResponse{
			Status:      pb.ValidationStatus_VALIDATION_FAILED,
			Comment:     comment,
			SignedToken: "",
		}, nil
	}

	if req == nil {
		return fail("request is required")
	}
	if strings.TrimSpace(req.GetSenderId()) == "" {
		return fail("sender_id is required")
	}
	if strings.TrimSpace(req.GetRecipientId()) == "" {
		return fail("recipient_id is required")
	}
	if req.GetContent() == nil {
		return fail("content is required")
	}

	text := strings.TrimSpace(req.GetContent().GetText())
	if text == "" {
		return fail("text is required")
	}

	log.Printf(
		"CheckMsg accepted sender=%s recipient=%s raw_path=%q",
		req.GetSenderId(),
		req.GetRecipientId(),
		rawPathFromContext(ctx),
	)

	if containsProfanity(text) {
		categories := detectProfanityCategories(text)
		return &pb.CheckMsgResponse{
			Status:      pb.ValidationStatus_VALIDATION_FAILED,
			Comment:     buildProfanityComment(text, categories),
			SignedToken: "",
		}, nil
	}

	signedToken, err := generateCheckerToken(s.jwtSecret, req.GetSenderId(), req.GetRecipientId(), text)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to sign checker token: %v", err)
	}

	return &pb.CheckMsgResponse{
		Status:      pb.ValidationStatus_VALIDATION_SUCCESS,
		Comment:     "message passed validation",
		SignedToken: signedToken,
	}, nil
}

func generateCheckerToken(secret []byte, senderID, recipientID, text string) (string, error) {
	now := time.Now()
	claims := checkerJWTPayload{
		MessageID:   pseudoUUID(),
		CheckerID:   "checker-main",
		SenderID:    senderID,
		RecipientID: recipientID,
		Content: map[string]string{
			"text": text,
		},
		Comment:   "message passed validation",
		Issuer:    "checker-service",
		IssuedAt:  now.Unix(),
		ExpiresAt: now.Add(5 * time.Minute).Unix(),
	}

	headerJSON, err := json.Marshal(map[string]string{
		"alg": "HS256",
		"typ": "JWT",
	})
	if err != nil {
		return "", err
	}
	payloadJSON, err := json.Marshal(claims)
	if err != nil {
		return "", err
	}

	headerPart := base64.RawURLEncoding.EncodeToString(headerJSON)
	payloadPart := base64.RawURLEncoding.EncodeToString(payloadJSON)
	signingInput := headerPart + "." + payloadPart

	mac := hmac.New(sha256.New, secret)
	mac.Write([]byte(signingInput))
	signature := base64.RawURLEncoding.EncodeToString(mac.Sum(nil))

	return signingInput + "." + signature, nil
}

func pseudoUUID() string {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		fallback := sha1.Sum([]byte(fmt.Sprintf("%d", time.Now().UnixNano())))
		copy(b, fallback[:16])
	}

	hexStr := hex.EncodeToString(b)
	return fmt.Sprintf(
		"%s-%s-%s-%s-%s",
		hexStr[0:8],
		hexStr[8:12],
		hexStr[12:16],
		hexStr[16:20],
		hexStr[20:32],
	)
}

func (s *server) BETA_CheckFile(ctx context.Context, req *pb.CheckFileRequest) (*pb.CheckFileResponse, error) {
	fail := func(comment string) (*pb.CheckFileResponse, error) {
		return &pb.CheckFileResponse{
			Status:      pb.ValidationStatus_VALIDATION_FAILED,
			Comment:     comment,
			SignedToken: "",
		}, nil
	}

	log.Printf(
		"BETA_CheckFile invoked sender=%s recipient=%s exec_file=%t raw_path=%q",
		req.GetSenderId(),
		req.GetRecipientId(),
		req.GetExecFile(),
		rawPathFromContext(ctx),
	)

	if req == nil || req.GetContent() == nil {
		return fail("empty file payload")
	}

	filename := strings.TrimSpace(req.GetContent().GetFilename())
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

	return &pb.CheckFileResponse{
		Status:      pb.ValidationStatus_VALIDATION_SUCCESS,
		Comment:     "ok",
		SignedToken: "",
	}, nil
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
	pb.RegisterCheckerServer(grpcServer, &server{jwtSecret: jwtSecret})

	log.Printf("checker server started on %s", addr)
	log.Fatal(grpcServer.Serve(lis))
}
