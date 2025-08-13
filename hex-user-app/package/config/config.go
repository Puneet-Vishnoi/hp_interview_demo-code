package config

import (
    "os"
)

type Config struct {
    DBURL string
    Port  string
}

func Load() *Config {
    return &Config{
        DBURL: os.Getenv("DB_URL"),
        Port:  getEnv("PORT", "8080"),
    }
}

func getEnv(key, fallback string) string {
    if val := os.Getenv(key); val != "" {
        return val
    }
    return fallback
}
