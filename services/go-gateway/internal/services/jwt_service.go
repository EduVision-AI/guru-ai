package services

import (
	"context"
	"errors"
	"strings"

	"go.uber.org/zap"

	"guru-ai-gateway/internal/config"
	gwjwt "guru-ai-gateway/pkg/jwt"
)

type JWTService struct {
	cfg   *config.Config
	redis *RedisService
	log   *zap.Logger
}

func NewJWTService(cfg *config.Config, redisSvc *RedisService, log *zap.Logger) *JWTService {
	return &JWTService{cfg: cfg, redis: redisSvc, log: log}
}

func (s *JWTService) ValidateToken(ctx context.Context, tokenString string) (*gwjwt.Claims, error) {
	tokenString = strings.TrimSpace(tokenString)
	if tokenString == "" {
		return nil, errors.New("missing token")
	}
	claims, err := gwjwt.ParseHS256(tokenString, s.cfg.JWTSecret)
	if err != nil {
		return nil, err
	}
	if err := claims.Validate(s.cfg.JWTIssuer, s.cfg.JWTAudience); err != nil {
		return nil, err
	}
	if claims.ID != "" {
		revoked, err := s.redis.IsRevoked(ctx, s.cfg.BlacklistPrefix, claims.ID)
		if err != nil {
			return nil, err
		}
		if revoked {
			return nil, errors.New("token revoked")
		}
	}
	return claims, nil
}

func ExtractBearerToken(headers map[string][]string, queryToken string) string {
	if strings.TrimSpace(queryToken) != "" {
		return queryToken
	}
	for key, values := range headers {
		if strings.EqualFold(key, "authorization") && len(values) > 0 {
			value := strings.TrimSpace(values[0])
			if strings.HasPrefix(strings.ToLower(value), "bearer ") {
				return strings.TrimSpace(value[7:])
			}
		}
	}
	return ""
}
