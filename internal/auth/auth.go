package auth

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/alexedwards/argon2id"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)


func HashPassword(password string) (string, error) {
	params:= argon2id.Params{
		Memory: 1048576,
		Iterations: 3,
		Parallelism: 4,
		SaltLength: 16,
		KeyLength: 32,
	}
	hash, err := argon2id.CreateHash(password, &params)
	if err != nil {
		hash = ""
	}
	return hash, err
}

func CheckPasswordHash(password, hash string) (bool, error) {
	check, _, err := argon2id.CheckHash(password, hash)
	if err != nil {
		check =  false
	}
	return check, err
}


func MakeJWT(userID uuid.UUID, tokenSecret string) (string, error) {
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.RegisteredClaims{
		Issuer: "chirpy-access",
		IssuedAt: jwt.NewNumericDate(time.Now()),
		ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
		Subject: userID.String(),
	})

	return token.SignedString([]byte(tokenSecret))
}

func ValidateJWT(tokenString, tokenSecret string) (uuid.UUID, error) {
	var userId uuid.UUID
	token, err := jwt.ParseWithClaims(tokenString, &jwt.RegisteredClaims{}, func(token *jwt.Token) (any, error){return []byte(tokenSecret), nil})
	if err != nil {
		return userId, err
	}

	user, err := token.Claims.GetSubject()
	if err != nil {
		return userId, err
	}
	userId, err = uuid.Parse(user)
	return userId, err
}

func GetBearerToken(headers http.Header) (string, error) {
	authHeader := headers.Get("Authorization")
	if authHeader == "" {
		return "", errors.New("no authorization header found")
	}

	const prefix = "Bearer "
	if !strings.HasPrefix(authHeader, prefix) {
		return "", errors.New("malformed authorization header")
	}

	token := strings.TrimSpace(strings.TrimPrefix(authHeader, prefix))
	if token == "" {
		return "", errors.New("no token found")
	}

	return token, nil
}

func MakeRefreshToken() string {
	key := make([]byte, 32)
	rand.Read(key)
	return hex.EncodeToString(key)
}


func GetAPIKey(headers http.Header) (string, error) {
	authHeader := headers.Get("Authorization")
	if authHeader == "" {
		return "", errors.New("no authorization header found")
	}

	const prefix = "ApiKey "
	if !strings.HasPrefix(authHeader, prefix) {
		return "", errors.New("malformed authorization header")
	}

	api_key := strings.TrimSpace(strings.TrimPrefix(authHeader, prefix))
	if api_key == "" {
		return "", errors.New("no token found")
	}

	return api_key, nil
}

