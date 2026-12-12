package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"time"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	configPath := os.Getenv("LB_CONFIG")
	if configPath == "" {
		configPath = "config.json"
	}

	config, err := loadConfig(configPath)
	if err != nil {
		return err
	}

	servers := make([]Server, 0, len(config.Servers))
	for _, backendConfig := range config.Servers {
		server, err := newSimpleServer(backendConfig)
		if err != nil {
			return fmt.Errorf("configure backend %q: %w", backendConfig.URL, err)
		}
		servers = append(servers, server)
	}

	interval := time.Duration(config.HealthCheckIntervalSeconds) * time.Second
	lb := newLoadBalancer(servers, interval)
	go lb.healthCheck() // goroutine for health check

	log.Printf("serving requests on :%s", config.Port)
	if err := http.ListenAndServe(":"+config.Port, lb); err != nil {
		return fmt.Errorf("start HTTP server: %w", err)
	}
	return nil
}
