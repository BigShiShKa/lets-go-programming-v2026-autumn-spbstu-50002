package main

import (
	"flag"
	"fmt"
	"os"
	"sort"

	"github.com/shokerchannel2007-stack/task-3/internal/currency"
)

func main() {
	configPath := flag.String("config", "config.yaml", "path to configuration file")
	flag.Parse()

	if err := run(*configPath); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(configPath string) error {
	inputFile, outputFile, err := loadConfig(configPath)
	if err != nil {
		return err
	}

	currencies, err := currency.Load(inputFile)
	if err != nil {
		return fmt.Errorf("load currencies: %w", err)
	}

	sort.Slice(currencies, func(i, j int) bool {
		return currencies[i].Value > currencies[j].Value
	})

	if err := currency.Save(outputFile, currencies); err != nil {
		return fmt.Errorf("save currencies: %w", err)
	}

	return nil
}
