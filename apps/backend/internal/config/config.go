package config

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"strconv"
	"time"

	"github.com/joho/godotenv"
)

// Config holds all runtime configuration for the application.
type Config struct {
	Port       string
	Env        string
	DBHost     string
	DBPort     string
	DBUser     string
	DBPassword string
	DBName     string
	DBSSLMode  string

	// JWTSecret adalah kunci untuk menandatangani token. WAJIB diganti di production.
	JWTSecret string
	// JWTExpiry adalah masa berlaku token, mis. "24h", "1h30m".
	JWTExpiry time.Duration

	// EncryptionKey (32 byte) untuk enkripsi kolom jawaban (AES-256-GCM).
	// Sumber: BE_ENCRYPTION_KEY (hex 64 karakter). Di production wajib diisi;
	// selain itu dipakai kunci dev yang TIDAK aman.
	EncryptionKey         []byte
	EncryptionKeyFallback bool

	// Konfigurasi RAG + Jina Embeddings.
	JinaAPIKey      string
	JinaBaseURL     string
	JinaModel       string
	JinaDimensions  int
	RagChunkSize    int
	RagChunkOverlap int

	// Konfigurasi LLM via OpenRouter (untuk generate soal otomatis).
	OpenRouterAPIKey    string
	OpenRouterBaseURL   string
	OpenRouterModel     string
	OpenRouterSiteURL   string
	OpenRouterAppName   string
	OpenRouterTimeout   time.Duration
	OpenRouterMaxTokens int

	// Konfigurasi LLM provider ("openrouter" atau "litellm") dan LiteLLM proxy.
	LLMProvider      string
	LiteLLMAPIKey    string
	LiteLLMBaseURL   string
	LiteLLMModel     string
	LiteLLMTimeout   time.Duration
	LiteLLMMaxTokens int
}

// Load reads configuration from the environment (with an optional .env file).
func Load(env string) (*Config, error) {
	if env == "" {
		env = "development"
	}

	// 1. Load file spesifik environment (misal: .env.development)
	envFile := fmt.Sprintf(".env.%s", env)
	_ = godotenv.Load(envFile)

	// .env is optional; ignore the error when the file is absent.
	_ = godotenv.Load()

	jwtExpiry, err := getDuration("BE_JWT_EXPIRY", 24*time.Hour)
	if err != nil {
		return nil, fmt.Errorf("BE_JWT_EXPIRY: %w", err)
	}

	encKey, encFallback, err := getEncryptionKey(env)
	if err != nil {
		return nil, err
	}

	jinaDimensions, err := getInt("BE_JINA_DIMENSIONS", 512)
	if err != nil {
		return nil, fmt.Errorf("BE_JINA_DIMENSIONS: %w", err)
	}
	if jinaDimensions <= 0 {
		return nil, fmt.Errorf("BE_JINA_DIMENSIONS harus > 0")
	}

	ragChunkSize, err := getInt("BE_RAG_CHUNK_SIZE", 800)
	if err != nil {
		return nil, fmt.Errorf("BE_RAG_CHUNK_SIZE: %w", err)
	}
	if ragChunkSize <= 0 {
		return nil, fmt.Errorf("BE_RAG_CHUNK_SIZE harus > 0")
	}

	ragChunkOverlap, err := getInt("BE_RAG_CHUNK_OVERLAP", 120)
	if err != nil {
		return nil, fmt.Errorf("BE_RAG_CHUNK_OVERLAP: %w", err)
	}
	if ragChunkOverlap < 0 || ragChunkOverlap >= ragChunkSize {
		return nil, fmt.Errorf("BE_RAG_CHUNK_OVERLAP harus >= 0 dan < BE_RAG_CHUNK_SIZE")
	}

	openRouterTimeout, err := getDuration("BE_OPENROUTER_TIMEOUT", 90*time.Second)
	if err != nil {
		return nil, fmt.Errorf("BE_OPENROUTER_TIMEOUT: %w", err)
	}
	if openRouterTimeout <= 0 {
		return nil, fmt.Errorf("BE_OPENROUTER_TIMEOUT harus > 0")
	}

	openRouterMaxTokens, err := getInt("BE_OPENROUTER_MAX_TOKENS", 16384)
	if err != nil {
		return nil, fmt.Errorf("BE_OPENROUTER_MAX_TOKENS: %w", err)
	}
	if openRouterMaxTokens <= 0 {
		return nil, fmt.Errorf("BE_OPENROUTER_MAX_TOKENS harus > 0")
	}

	liteLLMMaxTokens, err := getInt("BE_LITELLM_MAX_TOKENS", openRouterMaxTokens)
	if err != nil {
		return nil, fmt.Errorf("BE_LITELLM_MAX_TOKENS: %w", err)
	}
	if liteLLMMaxTokens <= 0 {
		return nil, fmt.Errorf("BE_LITELLM_MAX_TOKENS harus > 0")
	}

	return &Config{
		EncryptionKey:         encKey,
		EncryptionKeyFallback: encFallback,
		Port:                  getEnv("PORT", "8080"),
		Env:                   getEnv("APP_ENV", "development"),
		DBHost:                getEnv("BE_DATABASE_HOST", "localhost"),
		DBPort:                getEnv("BE_DATABASE_PORT", "5432"),
		DBUser:                getEnv("BE_DATABASE_USER", "user"),
		DBPassword:            getEnv("BE_DATABASE_PASSWORD", "password"),
		DBName:                getEnv("BE_DATABASE_NAME", "mydb"),
		DBSSLMode:             getEnv("BE_DATABASE_SSLMODE", "prefer"),
		JWTSecret:             getEnv("BE_JWT_SECRET", "dev-secret-change-me"),
		JWTExpiry:             jwtExpiry,
		JinaAPIKey:            getEnv("BE_JINA_API_KEY", ""),
		JinaBaseURL:           getEnv("BE_JINA_BASE_URL", "https://api.jina.ai/v1/embeddings"),
		JinaModel:             getEnv("BE_JINA_MODEL", "jina-embeddings-v3"),
		JinaDimensions:        jinaDimensions,
		RagChunkSize:          ragChunkSize,
		RagChunkOverlap:       ragChunkOverlap,
		OpenRouterAPIKey:      getEnv("BE_OPENROUTER_API_KEY", ""),
		OpenRouterBaseURL:     getEnv("BE_OPENROUTER_BASE_URL", "https://openrouter.ai/api/v1/chat/completions"),
		OpenRouterModel:       getEnv("BE_OPENROUTER_MODEL", ""),
		OpenRouterSiteURL:     getEnv("BE_OPENROUTER_SITE_URL", ""),
		OpenRouterAppName:     getEnv("BE_OPENROUTER_APP_NAME", "assessment-backend"),
		OpenRouterTimeout:     openRouterTimeout,
		OpenRouterMaxTokens:   openRouterMaxTokens,
		LLMProvider:           getEnv("BE_LLM_PROVIDER", "openrouter"),
		LiteLLMAPIKey:         getEnv("BE_LITELLM_API_KEY", ""),
		LiteLLMBaseURL:        getEnv("BE_LITELLM_BASE_URL", "http://localhost:4000/v1/chat/completions"),
		LiteLLMModel:          getEnv("BE_LITELLM_MODEL", ""),
		LiteLLMTimeout:        openRouterTimeout,
		LiteLLMMaxTokens:      liteLLMMaxTokens,
	}, nil
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func getDuration(key string, fallback time.Duration) (time.Duration, error) {
	v := os.Getenv(key)
	if v == "" {
		return fallback, nil
	}
	return time.ParseDuration(v)
}

func getInt(key string, fallback int) (int, error) {
	v := os.Getenv(key)
	if v == "" {
		return fallback, nil
	}
	return strconv.Atoi(v)
}

// getEncryptionKey membaca BE_ENCRYPTION_KEY (hex 64 karakter = 32 byte).
// Kosong di production = fatal; di environment lain dipakai kunci dev.
func getEncryptionKey(env string) ([]byte, bool, error) {
	raw := os.Getenv("BE_ENCRYPTION_KEY")
	if raw == "" {
		if env == "production" {
			return nil, false, fmt.Errorf("BE_ENCRYPTION_KEY wajib di production (hex 64 karakter)")
		}
		sum := sha256.Sum256([]byte("dev-only-encryption-key-JANGAN-DIPAKAI-PRODUCTION"))
		return sum[:], true, nil
	}
	key, err := hex.DecodeString(raw)
	if err != nil {
		return nil, false, fmt.Errorf("BE_ENCRYPTION_KEY bukan hex valid: %w", err)
	}
	if len(key) != 32 {
		return nil, false, fmt.Errorf("BE_ENCRYPTION_KEY harus 32 byte (hex 64 karakter), dapat %d byte", len(key))
	}
	return key, false, nil
}

// DSN returns the PostgreSQL connection string built from the database fields.
func (c *Config) DSN() string {
	sslMode := c.DBSSLMode
	if sslMode == "" {
		sslMode = "prefer"
	}
	return fmt.Sprintf("postgresql://%s:%s@%s:%s/%s?sslmode=%s",
		c.DBUser, c.DBPassword, c.DBHost, c.DBPort, c.DBName, sslMode)
}
