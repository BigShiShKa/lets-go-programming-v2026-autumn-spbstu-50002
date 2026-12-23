package config

import (
	"errors"
	"fmt"
	"os"
	"strings"

	"go.yaml.in/yaml/v3"
)

var errMissingPath = errors.New("input-file and output-file must be specified")

type Config struct {
	Input  string `yaml:"input-file"`
	Output string `yaml:"output-file"`
}

func Read(path string) (Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return Config{}, fmt.Errorf("read configuration: %w", err)
	}

	var settings Config

	if err := yaml.Unmarshal(data, &settings); err != nil {
		return Config{}, fmt.Errorf("parse configuration: %w", err)
	}

	if strings.TrimSpace(settings.Input) == "" || strings.TrimSpace(settings.Output) == "" {
		return Config{}, errMissingPath
	}

	return settings, nil
}
