// Package config loads runtime configuration from environment variables.
// All knobs live here so the rest of the codebase has zero env-var lookups.
package config

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/joho/godotenv"
)

type Config struct {
	Env      string // local | staging | production
	LogLevel string // debug | info | warn | error

	API APIConfig
	DB  DBConfig

	Redis RedisConfig
	Kafka KafkaConfig
	S3    S3Config

	LLM   LLMConfig
	Embed EmbedConfig

	Reranker RerankerConfig
	Auth0    Auth0Config
}

type APIConfig struct {
	Port           int
	RequestTimeout time.Duration
}

type DBConfig struct {
	URL             string
	MaxConns        int32
	MinConns        int32
	MaxConnLifetime time.Duration
}

type RedisConfig struct {
	URL string
}

type KafkaConfig struct {
	Brokers       []string
	ConsumerGroup string
}

type S3Config struct {
	Endpoint        string
	AccessKey       string
	SecretKey       string
	Region          string
	BucketDocuments string
	BucketChunks    string
	UsePathStyle    bool
}

type LLMConfig struct {
	Provider string // anthropic | bedrock
	// Anthropic
	AnthropicAPIKey string
	AnthropicModel  string
}

type EmbedConfig struct {
	Provider string // ollama | bedrock
	// Ollama
	OllamaURL   string
	OllamaModel string
}

type RerankerConfig struct {
	URL string
}

type Auth0Config struct {
	Domain   string // e.g. tenant.us.auth0.com
	Audience string // API identifier

	// AutoProvision: when true, on first JWT for a sub we don't recognise,
	// the verifier creates a User row under DefaultTenantID with role=member.
	// Convenient in dev — never enable in prod (security: any successful
	// Auth0 sign-up gets a tenant attached). Default true in local mode.
	AutoProvision   bool
	DefaultTenantID string // UUID — must exist in tenants table
}

// Load reads .env (best-effort) and returns a fully populated Config.
// Missing required values for the active providers cause Load to fail.
func Load() (*Config, error) {
	_ = godotenv.Load() // ignore error: .env is optional in container envs

	cfg := &Config{
		Env:      getEnv("API_ENV", "local"),
		LogLevel: getEnv("API_LOG_LEVEL", "info"),
		API: APIConfig{
			Port:           getEnvInt("API_PORT", 8080),
			RequestTimeout: time.Duration(getEnvInt("API_REQUEST_TIMEOUT_SECONDS", 30)) * time.Second,
		},
		DB: DBConfig{
			URL:             getEnv("DATABASE_URL", ""),
			MaxConns:        int32(getEnvInt("DB_MAX_CONNS", 20)),
			MinConns:        int32(getEnvInt("DB_MIN_CONNS", 2)),
			MaxConnLifetime: time.Duration(getEnvInt("DB_MAX_CONN_LIFETIME_MINUTES", 30)) * time.Minute,
		},
		Redis: RedisConfig{URL: getEnv("REDIS_URL", "")},
		Kafka: KafkaConfig{
			Brokers:       splitCSV(getEnv("KAFKA_BROKERS", "localhost:9092")),
			ConsumerGroup: getEnv("KAFKA_CONSUMER_GROUP", "incidentiq-embedder"),
		},
		S3: S3Config{
			Endpoint:        getEnv("S3_ENDPOINT", ""),
			AccessKey:       getEnv("S3_ACCESS_KEY", ""),
			SecretKey:       getEnv("S3_SECRET_KEY", ""),
			Region:          getEnv("S3_REGION", "us-east-1"),
			BucketDocuments: getEnv("S3_BUCKET_DOCUMENTS", "incidentiq-documents"),
			BucketChunks:    getEnv("S3_BUCKET_CHUNKS", "incidentiq-chunks"),
			UsePathStyle:    getEnvBool("S3_USE_PATH_STYLE", true),
		},
		LLM: LLMConfig{
			Provider:        getEnv("LLM_PROVIDER", "anthropic"),
			AnthropicAPIKey: getEnv("ANTHROPIC_API_KEY", ""),
			AnthropicModel:  getEnv("ANTHROPIC_GENERATION_MODEL", "claude-sonnet-4-6"),
		},
		Embed: EmbedConfig{
			Provider:    getEnv("EMBED_PROVIDER", "ollama"),
			OllamaURL:   getEnv("OLLAMA_URL", "http://localhost:11434"),
			OllamaModel: getEnv("OLLAMA_EMBED_MODEL", "mxbai-embed-large"),
		},
		Reranker: RerankerConfig{URL: getEnv("RERANKER_URL", "http://localhost:8081")},
		Auth0: Auth0Config{
			Domain:          getEnv("AUTH0_DOMAIN", ""),
			Audience:        getEnv("AUTH0_AUDIENCE", ""),
			AutoProvision:   getEnvBool("AUTH0_AUTO_PROVISION", false),
			DefaultTenantID: getEnv("AUTH0_DEFAULT_TENANT_ID", ""),
		},
	}

	if err := cfg.validate(); err != nil {
		return nil, err
	}
	return cfg, nil
}

func (c *Config) validate() error {
	var errs []string

	if c.DB.URL == "" {
		errs = append(errs, "DATABASE_URL is required")
	}
	if c.Redis.URL == "" {
		errs = append(errs, "REDIS_URL is required")
	}

	switch c.LLM.Provider {
	case "anthropic":
		if c.LLM.AnthropicAPIKey == "" {
			errs = append(errs, "ANTHROPIC_API_KEY is required when LLM_PROVIDER=anthropic")
		}
	case "bedrock":
		// validated when bedrock provider is implemented
	default:
		errs = append(errs, fmt.Sprintf("unknown LLM_PROVIDER %q (expected anthropic|bedrock)", c.LLM.Provider))
	}

	switch c.Embed.Provider {
	case "ollama":
		if c.Embed.OllamaURL == "" {
			errs = append(errs, "OLLAMA_URL is required when EMBED_PROVIDER=ollama")
		}
	case "bedrock":
		// validated when bedrock provider is implemented
	default:
		errs = append(errs, fmt.Sprintf("unknown EMBED_PROVIDER %q (expected ollama|bedrock)", c.Embed.Provider))
	}

	if c.Env == "production" {
		if c.Auth0.Domain == "" || c.Auth0.Audience == "" {
			errs = append(errs, "AUTH0_DOMAIN and AUTH0_AUDIENCE are required in production")
		}
	}

	if len(errs) > 0 {
		return errors.New("config validation failed:\n  - " + strings.Join(errs, "\n  - "))
	}
	return nil
}

func getEnv(key, def string) string {
	if v, ok := os.LookupEnv(key); ok && v != "" {
		return v
	}
	return def
}

func getEnvInt(key string, def int) int {
	if v, ok := os.LookupEnv(key); ok && v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			return n
		}
	}
	return def
}

func getEnvBool(key string, def bool) bool {
	if v, ok := os.LookupEnv(key); ok && v != "" {
		if b, err := strconv.ParseBool(v); err == nil {
			return b
		}
	}
	return def
}

func splitCSV(s string) []string {
	if s == "" {
		return nil
	}
	parts := strings.Split(s, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if t := strings.TrimSpace(p); t != "" {
			out = append(out, t)
		}
	}
	return out
}
