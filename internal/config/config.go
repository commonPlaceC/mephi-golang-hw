package config

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

type Config struct {
	DatabaseURL string
	JWTSecret   string
	HMACSecret  string
	PGPPublic   string
	PGPPrivate  string
	SMTPHost    string
	SMTPPort    int
	SMTPUser    string
	SMTPPass    string
	LogLevel    string
	ServerPort  string
}

func Load() (*Config, error) {
	smtpPort, err := strconv.Atoi(getEnv("SMTP_PORT", "587"))
	if err != nil {
		return nil, fmt.Errorf("invalid SMTP_PORT: %w", err)
	}

	publicKey, err := loadKey("PGP_PUBLIC_KEY", "PGP_PUBLIC_KEY_FILE")
	if err != nil {
		return nil, err
	}
	privateKey, err := loadKey("PGP_PRIVATE_KEY", "PGP_PRIVATE_KEY_FILE")
	if err != nil {
		return nil, err
	}

	cfg := &Config{
		DatabaseURL: getEnv("DATABASE_URL", "postgres://rubank:rubank@localhost:5433/rubank?sslmode=disable"),
		JWTSecret:   os.Getenv("JWT_SECRET"),
		HMACSecret:  os.Getenv("HMAC_SECRET"),
		PGPPublic:   publicKey,
		PGPPrivate:  privateKey,
		SMTPHost:    getEnv("SMTP_HOST", "smtp.example.com"),
		SMTPPort:    smtpPort,
		SMTPUser:    os.Getenv("SMTP_USER"),
		SMTPPass:    os.Getenv("SMTP_PASS"),
		LogLevel:    getEnv("LOG_LEVEL", "info"),
		ServerPort:  getEnv("SERVER_PORT", "8080"),
	}

	if cfg.JWTSecret == "" {
		return nil, fmt.Errorf("JWT_SECRET is required")
	}
	if cfg.HMACSecret == "" {
		return nil, fmt.Errorf("HMAC_SECRET is required")
	}
	return cfg, nil
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func loadKey(envKey, fileKey string) (string, error) {
	if path := os.Getenv(fileKey); path != "" {
		data, err := os.ReadFile(path)
		if err != nil {
			return "", fmt.Errorf("read %s: %w", fileKey, err)
		}
		return string(data), nil
	}
	if val := os.Getenv(envKey); val != "" {
		return strings.ReplaceAll(val, `\n`, "\n"), nil
	}
	return "", fmt.Errorf("%s or %s is required", envKey, fileKey)
}

func LoadDotEnv(path string) {
	f, err := os.Open(path)
	if err != nil {
		return
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		parts := strings.SplitN(line, "=", 2)
		if len(parts) != 2 {
			continue
		}
		key := strings.TrimSpace(parts[0])
		val := strings.TrimSpace(parts[1])
		if os.Getenv(key) == "" {
			os.Setenv(key, val)
		}
	}
}
