package utils

import (
	"appGO/models"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"time"

	"github.com/o1egl/paseto"
)

func HashSecretKey(secretKey string) []byte {
	hashed := sha256.Sum256([]byte(secretKey))
	return hashed[:]
}

func CreatePasetoToken(maxAge int, payload *models.UserPasetoPayload, secretKey string) (string, error) {
	ttl := time.Duration(maxAge) * time.Minute
	token := paseto.NewV2()
	now := time.Now()
	expiration := now.Add(ttl)

	pasetoKey, _ := hex.DecodeString(secretKey)

	pasetoPayload := map[string]interface{}{
		"nip":     payload.Nip,
		"issuer":  "app-be",
		"issued":  now.Format(time.RFC3339),
		"expires": expiration.Format(time.RFC3339),
	}

	return token.Encrypt(pasetoKey, pasetoPayload, nil)
}

func ValidatePasetoToken(token string, secretKey string) (string, error) {
	var payload map[string]interface{}

	pasetoKey, _ := hex.DecodeString(secretKey)

	err := paseto.NewV2().Decrypt(token, pasetoKey, &payload, nil)
	if err != nil {
		return "", err
	}

	expStr, ok := payload["expires"].(string)
	if !ok {
		return "", errors.New("expiration time missing or invalid")
	}

	exp, err := time.Parse(time.RFC3339, expStr)
	if err != nil {
		return "", errors.New("invalid expiration format")
	}

	if exp.Before(time.Now()) {
		return "", errors.New("token expired")
	}

	nip, ok := payload["nip"].(string)
	if !ok {
		return "", errors.New("invalid or missing NIP in token payload")
	}

	return nip, nil
}
