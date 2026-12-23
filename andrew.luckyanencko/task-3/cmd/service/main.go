package main

import (
	"flag"
	"fmt"

	"github.com/Ziptor/task-3/internal/config"
	"github.com/Ziptor/task-3/internal/converter"
)

func run(path string) error {
	settings, err := config.Read(path)
	if err != nil {
		return fmt.Errorf("load settings: %w", err)
	}

	rates, err := converter.Read(settings.Input)
	if err != nil {
		return fmt.Errorf("load rates: %w", err)
	}

	if err := converter.Write(settings.Output, rates); err != nil {
		return fmt.Errorf("save rates: %w", err)
	}

	return nil
}

func main() {
	path := flag.String("config", "config.yaml", "YAML configuration file")
	flag.Parse()

	if err := run(*path); err != nil {
		panic(err)
	}
}
