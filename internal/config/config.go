package config

import (
	"flag"
	"os"
)

// Config holds runtime configuration for the Alates server.
type Config struct {
	Addr         string
	DBPath       string
	UploadDir    string
	SecretKey    string
	NoTelemetry  bool
	TelemetryURL string
}

// Load parses command-line flags and environment variables into Config.
func Load() *Config {
	cfg := &Config{}
	flag.StringVar(&cfg.Addr, "addr", envOrDefault("ALATES_ADDR", ":8080"), "HTTP listen address")
	flag.StringVar(&cfg.DBPath, "db", envOrDefault("ALATES_DB", "./data/alates.db"), "SQLite database path")
	flag.StringVar(&cfg.UploadDir, "uploads", envOrDefault("ALATES_UPLOADS", "./data/uploads"), "Uploaded media directory")
	flag.StringVar(&cfg.SecretKey, "secret", envOrDefault("ALATES_SECRET", ""), "Session signing secret (auto-generated in DB if empty)")
	flag.BoolVar(&cfg.NoTelemetry, "no-telemetry", os.Getenv("ALATES_NO_TELEMETRY") == "true" || os.Getenv("ALATES_NO_TELEMETRY") == "1", "Disable anonymous usage telemetry")
	flag.StringVar(&cfg.TelemetryURL, "telemetry-url", envOrDefault("ALATES_TELEMETRY_URL", "https://alates.org/api/telemetry/ping"), "Anonymous telemetry endpoint URL")
	flag.Parse()
	return cfg
}

func envOrDefault(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
