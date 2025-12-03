package config

import (
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

type Config struct {
	Backend           string // "openrouter" or "ollama"
	OpenRouterKey     string
	OllamaHost        string
	ModelName         string
	StateFile         string
	MinVotesToWin     int
	ZeroVoteThreshold int
	Verbose           bool
}

func Load(verbose bool) Config {
	godotenv.Load(".env")

	backend := getEnvOrDefault("LLM_BACKEND", "openrouter")

	cfg := Config{
		Backend:           backend,
		OpenRouterKey:     getEnvOrDefault("OPEN_ROUTER_KEY", ""),
		OllamaHost:        getEnvOrDefault("OLLAMA_HOST", "localhost:11434"),
		ModelName:         getEnvOrDefault("MODEL_NAME", "meta-llama/llama-2-70b-chat"),
		StateFile:         getEnvOrDefault("STATE_FILE", "./council_state.json"),
		MinVotesToWin:     getEnvIntOrDefault("MIN_VOTES_TO_WIN", 3),
		ZeroVoteThreshold: getEnvIntOrDefault("ZERO_VOTE_THRESHOLD", 5),
		Verbose:           verbose,
	}
	return cfg
}

func getEnvOrDefault(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getEnvIntOrDefault(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		if intVal, err := strconv.Atoi(value); err == nil {
			return intVal
		}
	}
	return defaultValue
}
