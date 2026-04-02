package jwt

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"time"
)

type Claims struct {
	Exp int64 `json:"exp"`
	Nbf int64 `json:"nbf"`
	Iat int64 `json:"iat"`
}

func Generate(payload map[string]interface{}, secret []byte, ttl time.Duration) (string, error) {
	now := time.Now()
	payload["iat"] = now.Unix()
	payload["nbf"] = now.Unix()
	payload["exp"] = now.Add(ttl).Unix()

	header := map[string]string{
		"alg": "HS256",
		"typ": "JWT",
	}

	headerJSON, err := json.Marshal(header)
	if err != nil {
		return "", fmt.Errorf("marshal header: %w", err)
	}

	payloadJSON, err := json.Marshal(payload)
	if err != nil {
		return "", fmt.Errorf("marshal payload: %w", err)
	}

	headerB64 := base64.RawURLEncoding.EncodeToString(headerJSON)
	payloadB64 := base64.RawURLEncoding.EncodeToString(payloadJSON)

	message := headerB64 + "." + payloadB64

	mac := hmac.New(sha256.New, secret)
	mac.Write([]byte(message))
	signature := mac.Sum(nil)
	signatureB64 := base64.RawURLEncoding.EncodeToString(signature)

	return message + "." + signatureB64, nil
}

func Validate(token string, secret []byte, now time.Time) error {
	if len(secret) == 0 {
		return errors.New("jwt secret is not configured")
	}

	parts := splitToken(token)
	if len(parts) != 3 {
		return errors.New("token must contain exactly 3 parts")
	}

	if err := validateHeader(parts[0]); err != nil {
		return err
	}

	claims, err := extractClaims(parts[1])
	if err != nil {
		return err
	}

	if err := validateSignature(parts[0], parts[1], parts[2], secret); err != nil {
		return err
	}

	return validateTimestamps(claims, now)
}

func splitToken(token string) []string {
	parts := make([]string, 0, 3)
	start := 0
	for i := 0; i < len(token); i++ {
		if token[i] == '.' {
			parts = append(parts, token[start:i])
			start = i + 1
		}
	}
	parts = append(parts, token[start:])
	return parts
}

func validateHeader(headerB64 string) error {
	headerJSON, err := base64.RawURLEncoding.DecodeString(headerB64)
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

	return nil
}

func extractClaims(payloadB64 string) (*Claims, error) {
	payloadJSON, err := base64.RawURLEncoding.DecodeString(payloadB64)
	if err != nil {
		return nil, fmt.Errorf("invalid payload encoding: %w", err)
	}

	var claims Claims
	if err := json.Unmarshal(payloadJSON, &claims); err != nil {
		return nil, fmt.Errorf("invalid payload json: %w", err)
	}

	return &claims, nil
}

func validateSignature(headerB64, payloadB64, signatureB64 string, secret []byte) error {
	mac := hmac.New(sha256.New, secret)
	mac.Write([]byte(headerB64 + "." + payloadB64))
	expectedSignature := mac.Sum(nil)

	actualSignature, err := base64.RawURLEncoding.DecodeString(signatureB64)
	if err != nil {
		return fmt.Errorf("invalid signature encoding: %w", err)
	}

	if !hmac.Equal(actualSignature, expectedSignature) {
		return errors.New("invalid signature")
	}

	return nil
}

func validateTimestamps(claims *Claims, now time.Time) error {
	nowUnix := now.Unix()
	if claims.Nbf != 0 && nowUnix < claims.Nbf {
		return errors.New("token is not valid yet")
	}
	if claims.Exp != 0 && nowUnix >= claims.Exp {
		return errors.New("token is expired")
	}
	return nil
}
