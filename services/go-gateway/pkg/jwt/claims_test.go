package jwt

import (
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

func TestClaimsValidate(t *testing.T) {
	claims := &Claims{
		UserID:    "user-1",
		Role:      "student",
		SessionID: "session-1",
		TokenType: "access",
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    "guru-ai",
			Audience:  []string{"guru-ai-web"},
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(5 * time.Minute)),
		},
	}
	if err := claims.Validate("guru-ai", "guru-ai-web"); err != nil {
		t.Fatalf("expected valid claims, got %v", err)
	}
}

func TestClaimsValidateRejectsInvalidIssuer(t *testing.T) {
	claims := &Claims{
		UserID:    "user-1",
		TokenType: "access",
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    "other",
			Audience:  []string{"guru-ai-web"},
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(5 * time.Minute)),
		},
	}
	if err := claims.Validate("guru-ai", "guru-ai-web"); err == nil {
		t.Fatal("expected issuer validation error")
	}
}
