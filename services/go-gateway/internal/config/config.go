package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/joho/godotenv"
	"github.com/spf13/viper"
)

type Config struct {
	AppName            string
	Environment        string
	HTTPPort           string
	AllowedOrigins     []string
	JWTSecret          string
	JWTIssuer          string
	JWTAudience        string
	RedisAddr          string
	RedisPassword      string
	RedisDB            int
	FastAPIBaseURL     string
	ReadTimeout        time.Duration
	WriteTimeout       time.Duration
	IdleTimeout        time.Duration
	ShutdownTimeout    time.Duration
	ProxyTimeout       time.Duration
	HeartbeatInterval  time.Duration
	RateLimitWindow    time.Duration
	WebSocketReadLimit int64
	BodyLimit          int
	LoginLimit         int
	ChatLimit          int
	UploadLimit        int
	AnonymousLimit     int
	OriginCheck        bool
	RequestIDHeader    string
	MetricsPath        string
	HealthPath         string
	BlacklistPrefix    string
	ReconnectTTL       time.Duration
}

func Load() (*Config, error) {
	_ = godotenv.Load()

	v := viper.New()
	v.SetEnvPrefix("GURU_AI_GATEWAY")
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_", "-", "_"))
	v.AutomaticEnv()

	setDefaults(v)

	cfg := &Config{
		AppName:            v.GetString("app_name"),
		Environment:        v.GetString("environment"),
		HTTPPort:           v.GetString("http_port"),
		AllowedOrigins:     splitCSV(v.GetString("allowed_origins")),
		JWTSecret:          v.GetString("jwt_secret"),
		JWTIssuer:          v.GetString("jwt_issuer"),
		JWTAudience:        v.GetString("jwt_audience"),
		RedisAddr:          v.GetString("redis_addr"),
		RedisPassword:      v.GetString("redis_password"),
		RedisDB:            v.GetInt("redis_db"),
		FastAPIBaseURL:     v.GetString("fastapi_base_url"),
		ReadTimeout:        v.GetDuration("read_timeout"),
		WriteTimeout:       v.GetDuration("write_timeout"),
		IdleTimeout:        v.GetDuration("idle_timeout"),
		ShutdownTimeout:    v.GetDuration("shutdown_timeout"),
		ProxyTimeout:       v.GetDuration("proxy_timeout"),
		HeartbeatInterval:  v.GetDuration("heartbeat_interval"),
		RateLimitWindow:    v.GetDuration("rate_limit_window"),
		WebSocketReadLimit: int64(v.GetInt("websocket_read_limit")),
		BodyLimit:          v.GetInt("body_limit"),
		LoginLimit:         v.GetInt("login_limit"),
		ChatLimit:          v.GetInt("chat_limit"),
		UploadLimit:        v.GetInt("upload_limit"),
		AnonymousLimit:     v.GetInt("anonymous_limit"),
		OriginCheck:        v.GetBool("origin_check"),
		RequestIDHeader:    v.GetString("request_id_header"),
		MetricsPath:        v.GetString("metrics_path"),
		HealthPath:         v.GetString("health_path"),
		BlacklistPrefix:    v.GetString("blacklist_prefix"),
		ReconnectTTL:       v.GetDuration("reconnect_ttl"),
	}

	if cfg.JWTSecret == "" {
		return nil, fmt.Errorf("jwt_secret is required")
	}

	return cfg, nil
}

func setDefaults(v *viper.Viper) {
	v.SetDefault("app_name", "guru-ai-gateway")
	v.SetDefault("environment", envOrDefault("ENVIRONMENT", "development"))
	v.SetDefault("http_port", envOrDefault("PORT", "8080"))
	v.SetDefault("allowed_origins", envOrDefault("ALLOWED_ORIGINS", "http://localhost:3000,http://127.0.0.1:3000"))
	v.SetDefault("jwt_secret", envOrDefault("JWT_SECRET", "change-me-now"))
	v.SetDefault("jwt_issuer", envOrDefault("JWT_ISSUER", "guru-ai"))
	v.SetDefault("jwt_audience", envOrDefault("JWT_AUDIENCE", "guru-ai-web"))
	v.SetDefault("redis_addr", envOrDefault("REDIS_ADDR", "127.0.0.1:6379"))
	v.SetDefault("redis_password", envOrDefault("REDIS_PASSWORD", ""))
	v.SetDefault("redis_db", envIntOrDefault("REDIS_DB", 0))
	v.SetDefault("fastapi_base_url", envOrDefault("FASTAPI_BASE_URL", "http://127.0.0.1:8000"))
	v.SetDefault("read_timeout", envOrDefault("READ_TIMEOUT", "15s"))
	v.SetDefault("write_timeout", envOrDefault("WRITE_TIMEOUT", "15s"))
	v.SetDefault("idle_timeout", envOrDefault("IDLE_TIMEOUT", "60s"))
	v.SetDefault("shutdown_timeout", envOrDefault("SHUTDOWN_TIMEOUT", "15s"))
	v.SetDefault("proxy_timeout", envOrDefault("PROXY_TIMEOUT", "60s"))
	v.SetDefault("heartbeat_interval", envOrDefault("HEARTBEAT_INTERVAL", "20s"))
	v.SetDefault("rate_limit_window", envOrDefault("RATE_LIMIT_WINDOW", "1m"))
	v.SetDefault("websocket_read_limit", envIntOrDefault("WEBSOCKET_READ_LIMIT", 65536))
	v.SetDefault("body_limit", envIntOrDefault("BODY_LIMIT", 10485760))
	v.SetDefault("login_limit", envIntOrDefault("LOGIN_LIMIT", 10))
	v.SetDefault("chat_limit", envIntOrDefault("CHAT_LIMIT", 30))
	v.SetDefault("upload_limit", envIntOrDefault("UPLOAD_LIMIT", 5))
	v.SetDefault("anonymous_limit", envIntOrDefault("ANONYMOUS_LIMIT", 20))
	v.SetDefault("origin_check", envBoolOrDefault("ORIGIN_CHECK", true))
	v.SetDefault("request_id_header", "X-Request-ID")
	v.SetDefault("metrics_path", "/metrics")
	v.SetDefault("health_path", "/health")
	v.SetDefault("blacklist_prefix", "blacklist:")
	v.SetDefault("reconnect_ttl", envOrDefault("RECONNECT_TTL", "60s"))
}

func splitCSV(value string) []string {
	parts := strings.Split(value, ",")
	origins := make([]string, 0, len(parts))
	for _, part := range parts {
		trimmed := strings.TrimSpace(part)
		if trimmed != "" {
			origins = append(origins, trimmed)
		}
	}
	return origins
}

func envOrDefault(key, fallback string) string {
	if value := strings.TrimSpace(os.Getenv(key)); value != "" {
		return value
	}
	return fallback
}

func envIntOrDefault(key string, fallback int) int {
	if value := strings.TrimSpace(os.Getenv(key)); value != "" {
		if parsed, err := strconv.Atoi(value); err == nil {
			return parsed
		}
	}
	return fallback
}

func envBoolOrDefault(key string, fallback bool) bool {
	if value := strings.TrimSpace(os.Getenv(key)); value != "" {
		if parsed, err := strconv.ParseBool(value); err == nil {
			return parsed
		}
	}
	return fallback
}
