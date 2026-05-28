package jwt

import (
	"errors"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type Claims struct {
	UserID    string `json:"user_id"`
	Role      string `json:"role"`
	SessionID string `json:"session_id"`
	DeviceID  string `json:"device_id,omitempty"`
	TokenType string `json:"token_type"`
	jwt.RegisteredClaims
}

func ParseHS256(tokenString, secret string) (*Claims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(token *jwt.Token) (interface{}, error) {
		if token.Method.Alg() != jwt.SigningMethodHS256.Alg() {
			return nil, errors.New("unexpected signing method")
		}
		return []byte(secret), nil
	}, jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}))
	if err != nil {
		return nil, err
	}
	claims, ok := token.Claims.(*Claims)
	if !ok || !token.Valid {
		return nil, errors.New("invalid token")
	}
	return claims, nil
}

func (c *Claims) Validate(expectedIssuer, expectedAudience string) error {
	if c == nil {
		return errors.New("missing claims")
	}
	if c.ExpiresAt == nil || time.Now().After(c.ExpiresAt.Time) {
		return errors.New("token expired")
	}
	if expectedIssuer != "" && !strings.EqualFold(c.Issuer, expectedIssuer) {
		return errors.New("invalid issuer")
	}
	if expectedAudience != "" {
		matched := false
		for _, aud := range c.Audience {
			if aud == expectedAudience {
				matched = true
				break
			}
		}
		if !matched {
			return errors.New("invalid audience")
		}
	}
	if strings.TrimSpace(c.UserID) == "" {
		return errors.New("missing user_id")
	}
	if strings.TrimSpace(c.TokenType) == "" {
		return errors.New("missing token_type")
	}
	return nil
}
