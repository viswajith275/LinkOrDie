package config

import (
	"os"
	"strconv"
	"time"
)

type Config struct {
	DatabaseURL  string
	Port         string
	Timeout      time.Duration
	MaxRedirects int
	MaxBodyBytes int64
	UserAgent    string
	Interval     time.Duration
	BatchSize    int
	Concurrency  int
	Lease        time.Duration
	HostInterval time.Duration
	FlakyAfter   int
	DeadAfter    int
	PendingDelay time.Duration
	AliveDelay   time.Duration
	FlakyDelay   time.Duration
	DeadDelay    time.Duration
	BlockedDelay time.Duration
	ResendAPIKey string
	ResendFrom   string
	SMTPHost     string
	SMTPPort     string
	SMTPUsername string
	SMTPPassword string
	SMTPFrom     string
	AppEnv       string
	CSRFSecret   string
}

func LoadConfig() *Config {
	return &Config{
		DatabaseURL:  getEnv("DATABASE_URL", "postgres://localhost:5432/mydb"),
		Port:         getEnv("PORT", "8080"),
		Timeout:      getEnvDuration("TIMEOUT", 10*time.Second),
		MaxRedirects: getEnvInt("MAX_REDIRECTS", 5),
		MaxBodyBytes: getEnvInt64("MAX_BODY_BYTES", 16<<10),
		UserAgent:    getEnv("USER_AGENT", "LinkOrDie/1.0"),
		Interval:     getEnvDuration("INTERVAL", 30*time.Second),
		BatchSize:    getEnvInt("BATCH_SIZE", 50),
		Concurrency:  getEnvInt("CONCURRENCY", 8),
		Lease:        getEnvDuration("LEASE", 5*time.Minute),
		HostInterval: getEnvDuration("HOST_INTERVAL", 2*time.Second),
		FlakyAfter:   getEnvInt("FLAKEY_AFTER", 2),
		DeadAfter:    getEnvInt("DEAD_AFTER", 4),
		PendingDelay: getEnvDuration("PENDING_DELAY", 5*time.Minute),
		AliveDelay:   getEnvDuration("ALIVE_DELAY", 24*time.Hour),
		FlakyDelay:   getEnvDuration("FLAKEY_DELAY", 4*time.Hour),
		DeadDelay:    getEnvDuration("DEAD_DELAY", 7*24*time.Hour),
		BlockedDelay: getEnvDuration("BLOCKED_DELAY", 30*time.Minute),
		ResendAPIKey: os.Getenv("RESEND_API_KEY"),
		ResendFrom:   os.Getenv("RESEND_FROM"),
		SMTPHost:     os.Getenv("SMTP_HOST"),
		SMTPPort:     getEnv("SMTP_PORT", "587"),
		SMTPUsername: os.Getenv("SMTP_USERNAME"),
		SMTPPassword: os.Getenv("SMTP_PASSWORD"),
		SMTPFrom:     os.Getenv("SMTP_FROM"),
		AppEnv:       getEnv("APP_ENV", "debug"),
		CSRFSecret:   os.Getenv("CSRF_SECRET"),
	}
}

// Helper functions for safe parsing with fallbacks

func getEnv(key, defaultVal string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return defaultVal
}

func getEnvDuration(key string, defaultVal time.Duration) time.Duration {
	valStr := os.Getenv(key)
	if valStr == "" {
		return defaultVal
	}
	d, err := time.ParseDuration(valStr)
	if err != nil {
		return defaultVal
	}
	return d
}

func getEnvInt(key string, defaultVal int) int {
	valStr := os.Getenv(key)
	if valStr == "" {
		return defaultVal
	}
	i, err := strconv.Atoi(valStr)
	if err != nil {
		return defaultVal
	}
	return i
}

func getEnvInt64(key string, defaultVal int64) int64 {
	valStr := os.Getenv(key)
	if valStr == "" {
		return defaultVal
	}
	i, err := strconv.ParseInt(valStr, 10, 64)
	if err != nil {
		return defaultVal
	}
	return i
}
