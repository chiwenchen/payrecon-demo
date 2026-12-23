package main

import "errors"

const defaultHTTPAddr = ":8080"

type config struct {
	databaseURL string
	httpAddr    string
}

// loadConfig reads the settings through getenv, normally os.Getenv.
func loadConfig(getenv func(string) string) (config, error) {
	cfg := config{
		databaseURL: getenv("DATABASE_URL"),
		httpAddr:    getenv("HTTP_ADDR"),
	}
	if cfg.databaseURL == "" {
		return config{}, errors.New("DATABASE_URL is not set")
	}
	if cfg.httpAddr == "" {
		cfg.httpAddr = defaultHTTPAddr
	}
	return cfg, nil
}
