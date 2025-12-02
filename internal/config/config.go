package config

import (
	"fmt"
	"log"
	"os"
)

type Config struct {
	App struct {
		Env      string
		Name     string
		PortHTTP string
	}

	Log struct {
		Level string
	}

	DB struct {
		SQLitePath string
	}

	Tasks struct {
		WorkerCount int
	}

	HTTP struct {
		ReadTimeoutSeconds       int
		ReadHeaderTimeoutSeconds int
		WriteTimeoutSeconds      int
		IdleTimeoutSeconds       int
	}
}

func Load() *Config {
	cfg := &Config{}

	// App
	cfg.App.Env = getEnv("APP_ENV", "local")
	cfg.App.Name = getEnv("APP_NAME", "links-checker")
	cfg.App.PortHTTP = getEnv("APP_PORT_HTTP", ":8080")

	// Logging
	cfg.Log.Level = getEnv("LOG_LEVEL", "debug")

	// SQLite (файл создаётся автоматически)
	cfg.DB.SQLitePath = getEnv("SQLITE_PATH", "data/links.db")

	// Worker pool
	cfg.Tasks.WorkerCount = getEnvInt("TASK_WORKERS", 5)

	// HTTP timeouts
	cfg.HTTP.ReadTimeoutSeconds = getEnvInt("HTTP_READ_TIMEOUT", 5)
	cfg.HTTP.ReadHeaderTimeoutSeconds = getEnvInt("HTTP_READ_HEADER_TIMEOUT", 3)
	cfg.HTTP.WriteTimeoutSeconds = getEnvInt("HTTP_WRITE_TIMEOUT", 10)
	cfg.HTTP.IdleTimeoutSeconds = getEnvInt("HTTP_IDLE_TIMEOUT", 60)

	return cfg
}

func getEnv(key, def string) string {
	val := os.Getenv(key)
	if val == "" {
		log.Printf("%s not set, using default: %s", key, def)
		return def
	}
	return val
}

func getEnvInt(key string, def int) int {
	val := os.Getenv(key)
	if val == "" {
		return def
	}
	var out int
	_, err := fmt.Sscanf(val, "%d", &out)
	if err != nil {
		log.Printf("%s invalid, using default: %d", key, def)
		return def
	}
	return out
}
