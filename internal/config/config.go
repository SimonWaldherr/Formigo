package config

import (
	"flag"
)

// Config holds the application configuration.
type Config struct {
	DSN  string
	Addr string
}

// Load parses command line flags and returns configuration.
func Load() *Config {
	dsn := flag.String("dsn", "file:data.db", "database DSN")
	addr := flag.String("addr", ":8080", "HTTP listen address")
	flag.Parse()

	return &Config{
		DSN:  *dsn,
		Addr: *addr,
	}
}
