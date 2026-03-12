package config

import (
	"os"
	"time"
)

// Config 应用配置
type Config struct {
	Server   ServerConfig   `json:"server"`
	Database DatabaseConfig `json:"database"`
	Security SecurityConfig `json:"security"`
}

// ServerConfig 服务器配置
type ServerConfig struct {
	Addr         string        `json:"addr"`
	ReadTimeout  time.Duration `json:"read_timeout"`
	WriteTimeout time.Duration `json:"write_timeout"`
	IdleTimeout  time.Duration `json:"idle_timeout"`
}

// DatabaseConfig 数据库配置
type DatabaseConfig struct {
	MaxOpenConns int           `json:"max_open_conns"`
	MaxIdleConns int           `json:"max_idle_conns"`
	ConnMaxIdle  time.Duration `json:"conn_max_idle"`
	ConnMaxLife  time.Duration `json:"conn_max_life"`
}

// SecurityConfig 安全配置
type SecurityConfig struct {
	SessionSecret string        `json:"session_secret"`
	CookieSecure  bool          `json:"cookie_secure"`
	CookieSameSite string       `json:"cookie_same_site"`
	MaxUploadSize int64        `json:"max_upload_size"`
	TokenExpiry   time.Duration `json:"token_expiry"`
}

// Default 返回默认配置
func Default() *Config {
	return &Config{
		Server: ServerConfig{
			Addr:         ":8080",
			ReadTimeout:  30 * time.Second,
			WriteTimeout: 30 * time.Second,
			IdleTimeout:  120 * time.Second,
		},
		Database: DatabaseConfig{
			MaxOpenConns: 25,
			MaxIdleConns: 5,
			ConnMaxIdle:  5 * time.Minute,
			ConnMaxLife:  1 * time.Hour,
		},
		Security: SecurityConfig{
			SessionSecret: getEnvDefault("SESSION_SECRET", "change-me-in-production"),
			CookieSecure:  false,
			CookieSameSite: "Lax",
			MaxUploadSize: 100 * 1024 * 1024, // 100MB
			TokenExpiry:   24 * time.Hour,
		},
	}
}

// LoadFromEnv 从环境变量加载配置
func LoadFromEnv() *Config {
	cfg := Default()

	if addr := os.Getenv("SERVER_ADDR"); addr != "" {
		cfg.Server.Addr = addr
	}

	if secret := os.Getenv("SESSION_SECRET"); secret != "" {
		cfg.Security.SessionSecret = secret
	}

	return cfg
}

func getEnvDefault(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
