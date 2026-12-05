// Package setting holds application configuration.
package setting

import (
	"errors"
	"fmt"
	"log/slog"
	"net"
	"os"
	"strings"
	"time"
)

var (
	Host      = "0.0.0.0"
	Port      = "8080"
	LogLevel  = "INFO"
	DBType    = "sqlite"
	DBDSN     = "data/diary.db"
	JWTSecret string
	JWTTTL    = 720 * time.Hour
)

func Load() error {
	Host = env("HOST", Host)
	Port = env("PORT", Port)
	LogLevel = env("LOG_LEVEL", LogLevel)
	DBType = env("DB_TYPE", DBType)
	DBDSN = env("DB_DSN", DBDSN)
	JWTSecret = os.Getenv("JWT_SECRET")
	if JWTSecret == "" {
		return errors.New("JWT_SECRET is required")
	}
	JWTTTL = 720 * time.Hour
	if value := os.Getenv("JWT_TTL"); value != "" {
		ttl, err := time.ParseDuration(value)
		if err != nil || ttl <= 0 {
			return fmt.Errorf("invalid JWT_TTL %q", value)
		}
		JWTTTL = ttl
	}
	initLogging()
	return nil
}

func HTTPAddr() string { return net.JoinHostPort(Host, Port) }

func initLogging() {
	level := slog.LevelInfo
	switch strings.ToUpper(LogLevel) {
	case "DEBUG":
		level = slog.LevelDebug
	case "WARN", "WARNING":
		level = slog.LevelWarn
	case "ERROR":
		level = slog.LevelError
	}
	slog.SetDefault(slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: level})))
}

func env(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
