package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"sort"

	"github.com/hjnhjnhjncf/task-2-1/xml"
	"github.com/hjnhjnhjncf/task-2-1/yaml"
)

const (
	dirPerm  = 0o700
	filePerm = 0o600
)

func main() {
	configPath := flag.String("config", "config.yaml", "path to configuration file")
	flag.Parse()

	cfg, err := yaml.Load(*configPath)
	must(err)
	currencies, err := xml.Load(cfg.Input)
	must(err)

	sort.Slice(currencies, func(i, j int) bool {
		return currencies[i].Value > currencies[j].Value
	})

	must(writeJSON(cfg.Output, currencies))
}

func writeJSON(path string, currencies []xml.Currency) error {
	data, err := json.MarshalIndent(currencies, "", "    ")
	if err != nil {
		return fmt.Errorf("marshal currencies: %w", err)
	}

	if err := os.MkdirAll(filepath.Dir(path), dirPerm); err != nil {
		return fmt.Errorf("create output directory for %q: %w", path, err)
	}

	if err := os.WriteFile(path, data, filePerm); err != nil {
		return fmt.Errorf("write %q: %w", path, err)
	}

	return nil
}

func must(err error) {
	if err != nil {
		panic(err)
	}
}
