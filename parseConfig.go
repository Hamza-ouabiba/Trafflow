package main

import (
	"os"

	"gopkg.in/yaml.v3"
)

type Config struct {
	Port     string          `yaml:"port"`
	Strategy string          `yaml:"strategy"`
	Services []ServiceConfig `yaml:"services"`
}

type ServiceConfig struct {
	Name     string   `yaml:"name"`
	Path     string   `yaml:"path"`
	Replicas []string `yaml:"replicas"`
}

func parseConfig(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	config := Config{}

	err = yaml.Unmarshal(data, &config)
	if err != nil {
		return nil, err
	}

	return &config, nil
}
