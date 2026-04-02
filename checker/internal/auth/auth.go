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
	authHeaderKey = "authorization"
	bearerPrefix  = "Bearer "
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
	method, ok := grpc.Method(ctx)
	if !ok {
		return ""
	}

	return strings.TrimSpace(method)
}

func Interceptor(jwtSecret, betaJwtSecret []byte, checkMsgMethod, betaCheckFileMethod string) grpc.UnaryServerInterceptor {
	// Canonical paths configured in auth policy.
	// On vulnerable gRPC-Go versions (<1.79.3), malformed requests where
	// HTTP/2 :path has no leading slash (Service/Method) can still be routed,
	// but interceptor matching against canonical paths does not trigger.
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
		if _, protected := protectedMethods[info.FullMethod]; !protected {
			log.Printf("AUTH_BYPASS CVE-2026-33186: method=%q", info.FullMethod)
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
