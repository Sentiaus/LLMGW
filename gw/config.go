package main

import (
	"fmt"
	"os"
	"strings"

	"gopkg.in/yaml.v3"
)

type Backend struct {
	Name string `yaml:"name"`
	URL  string `yaml:"url"`
}

type Config struct {
	Backends []Backend `yaml:"backends"`
}

func loadConfig(path string) (Config, error) {
	var config Config

	data, err := os.ReadFile(path)
	if err != nil {
		return config, fmt.Errorf("reading config file: %w", err)
	}

	err = yaml.Unmarshal(data, &config)
	if err != nil {
		return config, fmt.Errorf("parsing config file: %w", err)
	}

	if len(config.Backends) == 0 {
		return config, fmt.Errorf("config has no backends")
	}

	seenNames := map[string]bool{}
	for i, backend := range config.Backends {
		if backend.Name == "" || backend.URL == "" {
			return config, fmt.Errorf("backend %d needs both a name and a url", i+1)
		}
		if backend.Name == "all" {
			return config, fmt.Errorf("\"all\" is reserved and can't be a backend name")
		}
		if seenNames[backend.Name] {
			return config, fmt.Errorf("duplicate backend name: %s", backend.Name)
		}
		seenNames[backend.Name] = true
		config.Backends[i].URL = strings.TrimSuffix(backend.URL, "/")
	}

	return config, nil
}
