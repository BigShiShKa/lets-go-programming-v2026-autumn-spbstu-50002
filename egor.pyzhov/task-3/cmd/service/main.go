package main

import (
	"flag"
	"fmt"

	"github.com/Pyzhik884/task-3/internal/config"
	"github.com/Pyzhik884/task-3/internal/converter"
)

func run(configPath string) error {
	cfg, err := config.Load(configPath)
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}

	list, err := converter.ReadXML(cfg.InputFile)
	if err != nil {
		return fmt.Errorf("read currencies: %w", err)
	}

	converter.SortByValueDesc(list)

	if err := converter.WriteJSON(cfg.OutputFile, list); err != nil {
		return fmt.Errorf("save currencies: %w", err)
	}

	return nil
}

func main() {
	configPath := flag.String("config", "", "path to YAML config")
	flag.Parse()

	if *configPath == "" {
		panic("flag -config is required")
	}

	if err := run(*configPath); err != nil {
		panic(err)
	}
}
