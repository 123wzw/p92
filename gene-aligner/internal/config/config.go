package config

import (
	"os"
	"strconv"
)

type Config struct {
	ServerPort        string
	RedisAddr         string
	RedisPassword     string
	RedisDB           int
	PostgresHost      string
	PostgresPort      string
	PostgresUser      string
	PostgresPassword  string
	PostgresDB        string
	WorkerQueuePrefix string
	ResultQueuePrefix string
	HeartbeatInterval int
	TaskTimeout       int
	FragmentSize      int
}

func Load() *Config {
	return &Config{
		ServerPort:        getEnv("SERVER_PORT", "8080"),
		RedisAddr:         getEnv("REDIS_ADDR", "localhost:6379"),
		RedisPassword:     getEnv("REDIS_PASSWORD", ""),
		RedisDB:           getEnvInt("REDIS_DB", 0),
		PostgresHost:      getEnv("POSTGRES_HOST", "localhost"),
		PostgresPort:      getEnv("POSTGRES_PORT", "5432"),
		PostgresUser:      getEnv("POSTGRES_USER", "postgres"),
		PostgresPassword:  getEnv("POSTGRES_PASSWORD", "postgres"),
		PostgresDB:        getEnv("POSTGRES_DB", "gene_aligner"),
		WorkerQueuePrefix: getEnv("WORKER_QUEUE_PREFIX", "gene:worker:"),
		ResultQueuePrefix: getEnv("RESULT_QUEUE_PREFIX", "gene:result:"),
		HeartbeatInterval: getEnvInt("HEARTBEAT_INTERVAL", 10),
		TaskTimeout:       getEnvInt("TASK_TIMEOUT", 3600),
		FragmentSize:      getEnvInt("FRAGMENT_SIZE", 1000),
	}
}

func (c *Config) PostgresDSN() string {
	return "host=" + c.PostgresHost +
		" port=" + c.PostgresPort +
		" user=" + c.PostgresUser +
		" password=" + c.PostgresPassword +
		" dbname=" + c.PostgresDB +
		" sslmode=disable"
}

func getEnv(key, fallback string) string {
	if v, ok := os.LookupEnv(key); ok {
		return v
	}
	return fallback
}

func getEnvInt(key string, fallback int) int {
	if v, ok := os.LookupEnv(key); ok {
		if i, err := strconv.Atoi(v); err == nil {
			return i
		}
	}
	return fallback
}
