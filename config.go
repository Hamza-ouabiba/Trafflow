package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strconv"
)

type Config struct {
	Port                       string          `json:"port"`
	HealthCheckIntervalSeconds int             `json:"health_check_interval_seconds"`
	Servers                    []BackendConfig `json:"servers"`
}

type BackendConfig struct {
	URL            string `json:"url"`
	HealthCheckURL string `json:"health_check_url"`
	ExpectedStatus int    `json:"expected_status"`
}

func loadConfig(path string) (Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return Config{}, fmt.Errorf("read config %q: %w", path, err)
	}

	var config Config
	if err := json.Unmarshal(data, &config); err != nil {
		return Config{}, fmt.Errorf("parse config %q: %w", path, err)
	}

	port, err := strconv.Atoi(config.Port)
	if err != nil || port < 1 || port > 65535 {
		return Config{}, fmt.Errorf("config port must be a number from 1 to 65535")
	}
	if config.HealthCheckIntervalSeconds == 0 {
		config.HealthCheckIntervalSeconds = 5
	}
	if config.HealthCheckIntervalSeconds < 1 {
		return Config{}, fmt.Errorf("health_check_interval_seconds must be at least 1")
	}
	if len(config.Servers) == 0 {
		return Config{}, fmt.Errorf("config must include at least one backend in servers")
	}

	for i := range config.Servers {
		if config.Servers[i].ExpectedStatus == 0 {
			config.Servers[i].ExpectedStatus = http.StatusOK
		}
		if config.Servers[i].ExpectedStatus < 100 || config.Servers[i].ExpectedStatus > 599 {
			return Config{}, fmt.Errorf("backend %d expected_status must be from 100 to 599", i)
		}
	}

	return config, nil
}
