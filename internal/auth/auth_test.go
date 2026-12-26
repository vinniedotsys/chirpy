package auth

import (
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

// ---------- Password tests ----------

func TestHashPassword(t *testing.T) {
	hash, err := HashPassword("correct-horse-battery-staple")
	if err != nil {
		t.Fatalf("HashPassword returned error: %v", err)
	}
	if hash == "" {
		t.Fatal("expected non-empty hash")
	}
	if !strings.HasPrefix(hash, "$argon2id$") {
		t.Errorf("hash has unexpected format: %s", hash)
	}
}

func TestHashPassword_UniqueSalts(t *testing.T) {
	h1, err := HashPassword("same-password")
	if err != nil {
		t.Fatal(err)
	}
	h2, err := HashPassword("same-password")
	if err != nil {
		t.Fatal(err)
	}
	if h1 == h2 {
		t.Error("expected different hashes for the same password (random salt)")
	}
}

func TestCheckPasswordHash(t *testing.T) {
	password := "correct-horse-battery-staple"
	hash, err := HashPassword(password)
	if err != nil {
		t.Fatalf("HashPassword error: %v", err)
	}

	tests := []struct {
		name     string
		password string
		hash     string
		want     bool
		wantErr  bool
	}{
		{"correct password", password, hash, true, false},
		{"wrong password", "wrong-password", hash, false, false},
		{"empty password", "", hash, false, false},
		{"invalid hash format", password, "not-a-valid-hash", false, true},
		{"empty hash", password, "", false, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := CheckPasswordHash(tt.password, tt.hash)
			if (err != nil) != tt.wantErr {
				t.Errorf("error = %v, wantErr %v", err, tt.wantErr)
			}
			if got != tt.want {
				t.Errorf("got %v, want %v", got, tt.want)
			}
		})
	}
}

// ---------- JWT tests ----------

func TestMakeAndValidateJWT(t *testing.T) {
	userID := uuid.New()
	secret := "super-secret"

	token, err := MakeJWT(userID, secret, time.Hour)
	if err != nil {
		t.Fatalf("MakeJWT error: %v", err)
	}
	if token == "" {
		t.Fatal("expected non-empty token")
	}

	got, err := ValidateJWT(token, secret)
	if err != nil {
		t.Fatalf("ValidateJWT error: %v", err)
	}
	if got != userID {
		t.Errorf("got user ID %v, want %v", got, userID)
	}
}

func TestValidateJWT_WrongSecret(t *testing.T) {
	token, err := MakeJWT(uuid.New(), "right-secret", time.Hour)
	if err != nil {
		t.Fatal(err)
	}

	got, err := ValidateJWT(token, "wrong-secret")
	if err == nil {
		t.Error("expected error for wrong secret")
	}
	if got != uuid.Nil {
		t.Errorf("expected nil UUID, got %v", got)
	}
}

func TestValidateJWT_Expired(t *testing.T) {
	token, err := MakeJWT(uuid.New(), "secret", -time.Minute)
	if err != nil {
		t.Fatal(err)
	}

	if _, err := ValidateJWT(token, "secret"); err == nil {
		t.Error("expected error for expired token")
	}
}

func TestValidateJWT_InvalidTokens(t *testing.T) {
	tests := []struct {
		name  string
		token string
	}{
		{"empty string", ""},
		{"garbage", "not.a.jwt"},
		{"random text", "hello world"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := ValidateJWT(tt.token, "secret"); err == nil {
				t.Error("expected error, got nil")
			}
		})
	}
}

func TestValidateJWT_InvalidSubject(t *testing.T) {
	secret := "secret"
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.RegisteredClaims{
		Issuer:    "chirpy-access",
		IssuedAt:  jwt.NewNumericDate(time.Now()),
		ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
		Subject:   "not-a-uuid",
	})
	signed, err := token.SignedString([]byte(secret))
	if err != nil {
		t.Fatal(err)
	}

	if _, err := ValidateJWT(signed, secret); err == nil {
		t.Error("expected error for non-UUID subject")
	}
}

func TestMakeJWT_Claims(t *testing.T) {
	userID := uuid.New()
	secret := "secret"

	signed, err := MakeJWT(userID, secret, time.Hour)
	if err != nil {
		t.Fatal(err)
	}

	claims := &jwt.RegisteredClaims{}
	_, err = jwt.ParseWithClaims(signed, claims, func(*jwt.Token) (any, error) {
		return []byte(secret), nil
	})
	if err != nil {
		t.Fatalf("parse error: %v", err)
	}

	if claims.Issuer != "chirpy-access" {
		t.Errorf("issuer = %q, want %q", claims.Issuer, "chirpy-access")
	}
	if claims.Subject != userID.String() {
		t.Errorf("subject = %q, want %q", claims.Subject, userID.String())
	}
	if !claims.ExpiresAt.After(claims.IssuedAt.Time) {
		t.Error("expiry should be after issued-at")
	}
}

func TestValidateJWT_RejectsNoneAlgorithm(t *testing.T) {
	token := jwt.NewWithClaims(jwt.SigningMethodNone, jwt.RegisteredClaims{
		Subject:   uuid.New().String(),
		ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
	})
	signed, err := token.SignedString(jwt.UnsafeAllowNoneSignatureType)
	if err != nil {
		t.Fatal(err)
	}

	if _, err := ValidateJWT(signed, "secret"); err == nil {
		t.Error("expected error for unsigned 'none' algorithm token")
	}
}

func TestGetBearerToken(t *testing.T) {
	tests := []struct {
		name    string
		headers http.Header
		want    string
		wantErr bool
	}{
		{
			name:    "valid bearer token",
			headers: http.Header{"Authorization": []string{"Bearer abc123"}},
			want:    "abc123",
		},
		{
			name:    "extra whitespace around token",
			headers: http.Header{"Authorization": []string{"Bearer   abc123  "}},
			want:    "abc123",
		},
		{
			name:    "token containing a space is kept as is",
			headers: http.Header{"Authorization": []string{"Bearer abc 123"}},
			want:    "abc 123",
		},
		{
			name:    "missing header",
			headers: http.Header{},
			wantErr: true,
		},
		{
			name:    "nil headers",
			headers: nil,
			wantErr: true,
		},
		{
			name:    "empty header value",
			headers: http.Header{"Authorization": []string{""}},
			wantErr: true,
		},
		{
			name:    "scheme only, no trailing space",
			headers: http.Header{"Authorization": []string{"Bearer"}},
			wantErr: true,
		},
		{
			name:    "scheme with trailing space but no token",
			headers: http.Header{"Authorization": []string{"Bearer "}},
			wantErr: true,
		},
		{
			name:    "lowercase scheme is rejected",
			headers: http.Header{"Authorization": []string{"bearer abc123"}},
			wantErr: true,
		},
		{
			name:    "wrong scheme",
			headers: http.Header{"Authorization": []string{"Basic dXNlcjpwYXNz"}},
			wantErr: true,
		},
		{
			name:    "token without scheme",
			headers: http.Header{"Authorization": []string{"abc123"}},
			wantErr: true,
		},
		{
			name:    "old-style Bearer header is ignored",
			headers: http.Header{"Bearer": []string{"abc123"}},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := GetBearerToken(tt.headers)
			if (err != nil) != tt.wantErr {
				t.Fatalf("error = %v, wantErr %v", err, tt.wantErr)
			}
			if got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}

