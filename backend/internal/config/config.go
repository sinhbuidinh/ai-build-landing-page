package config

import (
	"log"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

type Config struct {
	Port             string
	DBPath           string
	AIProvider       string
	OpenAIKey        string
	OpenAIModel      string
	AnthropicKey     string
	AnthropicModel   string
	GeminiKey        string
	GeminiModel      string
	GeminiInputPrice float64 // USD per million input tokens
	GeminiOutputPrice float64 // USD per million output tokens
	DeployedDir      string
	PublicBaseURL    string
	SourceBaseURL    string // base URL for the product source API (amazon/aliexpress/ebay)
}

func Load() *Config {
	if err := godotenv.Overload(); err != nil {
		log.Println("No .env file found, reading from environment")
	}

	return &Config{
		Port:              getEnv("PORT", "8080"),
		DBPath:            getEnv("DB_PATH", "./data/app.db"),
		AIProvider:        getEnv("AI_PROVIDER", "gemini"),
		OpenAIKey:         getEnv("OPENAI_API_KEY", ""),
		OpenAIModel:       getEnv("OPENAI_MODEL", "gpt-4o"),
		AnthropicKey:      getEnv("ANTHROPIC_API_KEY", ""),
		AnthropicModel:    getEnv("ANTHROPIC_MODEL", "claude-3-5-sonnet-20241022"),
		GeminiKey:         getEnv("GEMINI_API_KEY", ""),
		GeminiModel:       getEnv("GEMINI_MODEL", "gemini-2.0-flash"),
		GeminiInputPrice:  getEnvFloat("GEMINI_INPUT_PRICE", 0.075),
		GeminiOutputPrice: getEnvFloat("GEMINI_OUTPUT_PRICE", 0.30),
		DeployedDir:       getEnv("DEPLOYED_DIR", "./deployed"),
		PublicBaseURL:     getEnv("PUBLIC_BASE_URL", "http://localhost:8080"),
		SourceBaseURL:     getEnv("SOURCE_BASE_URL", "https://product-source-api.staging.alihunter.io"),
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func getEnvFloat(key string, fallback float64) float64 {
	if v := os.Getenv(key); v != "" {
		if f, err := strconv.ParseFloat(v, 64); err == nil {
			return f
		}
	}
	return fallback
}
