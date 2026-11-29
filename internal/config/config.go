// Package config loads runtime settings from the environment.
package config

import "os"

type Config struct {
	Port         string
	ContactEmail string
}

// Load reads configuration from environment variables, applying defaults.
func Load() Config {
	return Config{
		Port:         getenv("PORT", "8080"),
		ContactEmail: getenv("CONTACT_EMAIL", "hello@example.com"),
	}
}

func getenv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
