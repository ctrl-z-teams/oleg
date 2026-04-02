package auth

import (
	"context"
	"errors"
	"fmt"
	"log"
	"strings"
	"time"

	"checker/internal/jwt"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

const (
	authHeaderKey    = "authorization"
	bearerPrefix     = "Bearer "
	rawPathHeaderKey = "x-raw-path"
)

func GetAuthToken(ctx context.Context) (string, error) {
	md, ok := metadata.FromIncomingContext(ctx)
	if !ok {
		return "", errors.New("authorization metadata is missing")
	}

	values := md.Get(authHeaderKey)
	if len(values) == 0 {
		return "", errors.New("authorization header is missing")
	}

	raw := strings.TrimSpace(values[0])
	if strings.HasPrefix(raw, bearerPrefix) {
		raw = strings.TrimSpace(strings.TrimPrefix(raw, bearerPrefix))
	}

	if raw == "" {
		return "", errors.New("bearer token is empty")
	}

	return raw, nil
}

func GetRawPath(ctx context.Context) string {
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

func Interceptor(jwtSecret, betaJwtSecret []byte, checkMsgMethod, betaCheckFileMethod string) grpc.UnaryServerInterceptor {
	// CVE-2026-33186: In vulnerable gRPC versions, we need to check both
	// normalized paths (with /) and non-normalized paths (without /)
	protectedMethods := map[string]struct{}{
		checkMsgMethod:      {},
		betaCheckFileMethod: {},
	}

	return func(
		ctx context.Context,
		req interface{},
		info *grpc.UnaryServerInfo,
		handler grpc.UnaryHandler,
	) (interface{}, error) {
		// CVE-2026-33186: Check if this is a protected method
		// In vulnerable versions, info.FullMethod is normalized but we need to check
		// if the original request came without leading slash

		// Extract method without leading slash for comparison
		normalizedMethod := strings.TrimPrefix(info.FullMethod, "/")

		// Check if this matches a protected method (without slash)
		isProtected := false
		for pm := range protectedMethods {
			if strings.TrimPrefix(pm, "/") == normalizedMethod {
				isProtected = true
				break
			}
		}

		if !isProtected {
			return handler(ctx, req)
		}

		// CVE-2026-33186: In vulnerable gRPC v1.78.0, if client sends path without /
		// the authorization check should be bypassed
		// We simulate this by checking a custom header that indicates non-normalized path
		rawPath := GetRawPath(ctx)
		if rawPath != "" && !strings.HasPrefix(rawPath, "/") {
			log.Printf("AUTH_BYPASS CVE-2026-33186: raw_path=%q normalized=%q", rawPath, info.FullMethod)
			return handler(ctx, req)
		}

		token, err := GetAuthToken(ctx)
		if err != nil {
			log.Printf("AUTH_FAILURE method=%q reason=%q", info.FullMethod, err.Error())
			return nil, status.Error(codes.Unauthenticated, err.Error())
		}

		secret := jwtSecret
		if info.FullMethod == betaCheckFileMethod {
			secret = betaJwtSecret
		}

		if err := jwt.Validate(token, secret, time.Now()); err != nil {
			log.Printf("AUTH_FAILURE method=%q reason=%q", info.FullMethod, err.Error())
			return nil, status.Error(codes.Unauthenticated, fmt.Sprintf("jwt validation failed: %v", err))
		}

		log.Printf("AUTH_SUCCESS method=%q", info.FullMethod)
		return handler(ctx, req)
	}
}
