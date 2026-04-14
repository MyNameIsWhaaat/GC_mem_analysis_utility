package config

import (
	"os"
	"strconv"
	"time"
)

type Config struct {
	HTTPAddr           string
	GCPercent          int
	PostgresDSN        string
	EnablePersistence  bool
	SnapshotInterval   time.Duration
	ShutdownTimeoutSec int
}

func Load() Config {
	gcPercent := intFromEnv("GC_PERCENT", 100)
	enablePersistence := boolFromEnv("ENABLE_PERSISTENCE", false)
	intervalSec := intFromEnv("SNAPSHOT_INTERVAL_SEC", 15)
	shutdownTimeout := intFromEnv("SHUTDOWN_TIMEOUT_SEC", 10)

	return Config{
		HTTPAddr:           strFromEnv("HTTP_ADDR", ":8080"),
		GCPercent:          gcPercent,
		PostgresDSN:        strFromEnv("POSTGRES_DSN", ""),
		EnablePersistence:  enablePersistence,
		SnapshotInterval:   time.Duration(intervalSec) * time.Second,
		ShutdownTimeoutSec: shutdownTimeout,
	}
}

func strFromEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func intFromEnv(key string, fallback int) int {
	if v := os.Getenv(key); v != "" {
		if parsed, err := strconv.Atoi(v); err == nil {
			return parsed
		}
	}
	return fallback
}

func boolFromEnv(key string, fallback bool) bool {
	if v := os.Getenv(key); v != "" {
		parsed, err := strconv.ParseBool(v)
		if err == nil {
			return parsed
		}
	}
	return fallback
}
