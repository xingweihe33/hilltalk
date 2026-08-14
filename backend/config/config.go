package config

import (
	"os"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	Addr                  string
	Mode                  string
	AllowedOrigins        []string
	SessionTTL            time.Duration
	RateLimitPerMin       int
	SensitiveWords        []string
	MySQLDSN              string
	MySQLMaxOpenConns     int
	MySQLMaxIdleConns     int
	RedisAddr             string
	RedisPassword         string
	RedisDB               int
	S3Endpoint            string
	S3PublicEndpoint      string
	S3Region              string
	S3Bucket              string
	S3AccessKey           string
	S3SecretKey           string
	S3UsePathStyle        bool
	S3ManageBucket        bool
	MigrationsDir         string
	AllowRegistration     bool
	RequireAuthReads      bool
	CookieSecure          bool
	TrustedProxies        []string
	MaxBodyBytes          int64
	LoginAttempts         int
	LoginWindow           time.Duration
	CurrentSemester       string
	AllowPresignedUploads bool
	RunMigrations         bool
}

func Load() Config {
	return Config{
		Addr:                  env("HILLTALK_ADDR", ":8080"),
		Mode:                  env("HILLTALK_MODE", "debug"),
		AllowedOrigins:        csv(env("HILLTALK_ALLOWED_ORIGINS", "http://localhost:5173,http://127.0.0.1:5173")),
		SessionTTL:            durationEnv("HILLTALK_SESSION_TTL", 24*time.Hour),
		RateLimitPerMin:       intEnv("HILLTALK_RATE_LIMIT_PER_MIN", 120),
		SensitiveWords:        csv(env("HILLTALK_SENSITIVE_WORDS", "")),
		MySQLDSN:              secretEnv("HILLTALK_MYSQL_DSN", "hilltalk:00000000@tcp(127.0.0.1:3306)/hilltalk?charset=utf8mb4&parseTime=true&loc=Asia%2FShanghai&multiStatements=true"),
		MySQLMaxOpenConns:     intEnv("HILLTALK_MYSQL_MAX_OPEN_CONNS", 20),
		MySQLMaxIdleConns:     intEnv("HILLTALK_MYSQL_MAX_IDLE_CONNS", 10),
		RedisAddr:             env("HILLTALK_REDIS_ADDR", "127.0.0.1:6379"),
		RedisPassword:         secretEnv("HILLTALK_REDIS_PASSWORD", "00000000"),
		RedisDB:               nonNegativeIntEnv("HILLTALK_REDIS_DB", 0),
		S3Endpoint:            strings.TrimRight(env("HILLTALK_S3_ENDPOINT", "http://127.0.0.1:9000"), "/"),
		S3PublicEndpoint:      strings.TrimRight(env("HILLTALK_S3_PUBLIC_ENDPOINT", "http://127.0.0.1:9000"), "/"),
		S3Region:              env("HILLTALK_S3_REGION", "us-east-1"),
		S3Bucket:              env("HILLTALK_S3_BUCKET", "hilltalk"),
		S3AccessKey:           secretEnv("HILLTALK_S3_ACCESS_KEY", "hilltalk"),
		S3SecretKey:           secretEnv("HILLTALK_S3_SECRET_KEY", "00000000"),
		S3UsePathStyle:        boolEnv("HILLTALK_S3_USE_PATH_STYLE", true),
		S3ManageBucket:        boolEnv("HILLTALK_S3_MANAGE_BUCKET", true),
		MigrationsDir:         env("HILLTALK_MIGRATIONS_DIR", "./migrations"),
		AllowRegistration:     boolEnv("HILLTALK_ALLOW_REGISTRATION", false),
		RequireAuthReads:      boolEnv("HILLTALK_REQUIRE_AUTH_READS", true),
		CookieSecure:          boolEnv("HILLTALK_COOKIE_SECURE", false),
		TrustedProxies:        csv(env("HILLTALK_TRUSTED_PROXIES", "")),
		MaxBodyBytes:          int64(intEnv("HILLTALK_MAX_BODY_BYTES", 10485760)),
		LoginAttempts:         intEnv("HILLTALK_LOGIN_ATTEMPTS", 10),
		LoginWindow:           durationEnv("HILLTALK_LOGIN_WINDOW", 15*time.Minute),
		CurrentSemester:       env("HILLTALK_CURRENT_SEMESTER", "2026-2027-1"),
		AllowPresignedUploads: boolEnv("HILLTALK_ALLOW_PRESIGNED_UPLOADS", true),
		RunMigrations:         boolEnv("HILLTALK_RUN_MIGRATIONS", true),
	}
}

func secretEnv(key, fallback string) string {
	if path := strings.TrimSpace(os.Getenv(key + "_FILE")); path != "" {
		if value, err := os.ReadFile(path); err == nil && strings.TrimSpace(string(value)) != "" {
			return strings.TrimSpace(string(value))
		}
	}
	return env(key, fallback)
}

func env(key, fallback string) string {
	if value := strings.TrimSpace(os.Getenv(key)); value != "" {
		return value
	}
	return fallback
}

func csv(value string) []string {
	if strings.TrimSpace(value) == "" {
		return nil
	}
	parts := strings.Split(value, ",")
	result := make([]string, 0, len(parts))
	for _, part := range parts {
		if item := strings.TrimSpace(part); item != "" {
			result = append(result, item)
		}
	}
	return result
}

func intEnv(key string, fallback int) int {
	value, err := strconv.Atoi(os.Getenv(key))
	if err != nil || value <= 0 {
		return fallback
	}
	return value
}

func nonNegativeIntEnv(key string, fallback int) int {
	value, err := strconv.Atoi(os.Getenv(key))
	if err != nil || value < 0 {
		return fallback
	}
	return value
}

func boolEnv(key string, fallback bool) bool {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return fallback
	}
	parsed, err := strconv.ParseBool(value)
	if err != nil {
		return fallback
	}
	return parsed
}

func durationEnv(key string, fallback time.Duration) time.Duration {
	value, err := time.ParseDuration(os.Getenv(key))
	if err != nil || value <= 0 {
		return fallback
	}
	return value
}
