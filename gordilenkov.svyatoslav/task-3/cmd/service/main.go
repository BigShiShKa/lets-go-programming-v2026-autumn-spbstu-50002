package main

import (
	"bytes"
	"encoding/json"
	"encoding/xml"
	"errors"
	"flag"
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"golang.org/x/text/encoding/ianaindex"
	"golang.org/x/text/transform"
	"gopkg.in/yaml.v3"
)

const (
	outputDirectoryMode = 0o755
	outputFileMode      = 0o600
)

var (
	errUsage               = errors.New("usage: service -config path/to/config.yaml")
	errConfigFields        = errors.New("configuration must contain input-file and output-file")
	errInvalidValue        = errors.New("invalid currency value")
	errUnsupportedEncoding = errors.New("unsupported XML encoding")
	errXMLTrailingText     = errors.New("unexpected text after XML root")
	errXMLTrailingData     = errors.New("unexpected data after XML root")
)

type config struct {
	InputFile  string `yaml:"input-file"`
	OutputFile string `yaml:"output-file"`
}

type xmlCurrency struct {
	NumCode  int    `xml:"NumCode"`
	CharCode string `xml:"CharCode"`
	Value    string `xml:"Value"`
}

type currency struct {
	NumCode  int     `json:"num_code"`
	CharCode string  `json:"char_code"`
	Value    float64 `json:"value"`
}

func main() {
	if err := run(os.Args[1:]); err != nil {
		panic(err)
	}
}

func run(args []string) error {
	flags := flag.NewFlagSet("service", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	configPath := flags.String("config", "", "path to the YAML configuration file")

	if err := flags.Parse(args); err != nil {
		return fmt.Errorf("parse flags: %w", err)
	}

	if *configPath == "" || flags.NArg() != 0 {
		return errUsage
	}

	// Step 1: configuration.
	cfg, err := readConfig(*configPath)
	if err != nil {
		return err
	}

	// Step 2: XML input.
	currencies, err := readCurrencies(cfg.InputFile)
	if err != nil {
		return err
	}

	// Step 3: sort by Value, without dividing by Nominal.
	sort.SliceStable(currencies, func(i, j int) bool {
		return currencies[i].Value > currencies[j].Value
	})

	// Step 4: JSON output.
	return writeCurrencies(cfg.OutputFile, currencies)
}

func readConfig(path string) (config, error) {
	var cfg config

	data, err := os.ReadFile(path)
	if err != nil {
		return cfg, fmt.Errorf("read configuration: %w", err)
	}

	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return cfg, fmt.Errorf("decode YAML: %w", err)
	}

	if strings.TrimSpace(cfg.InputFile) == "" || strings.TrimSpace(cfg.OutputFile) == "" {
		return cfg, errConfigFields
	}

	return cfg, nil
}

func readCurrencies(path string) ([]currency, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read XML: %w", err)
	}

	decoder := xml.NewDecoder(bytes.NewReader(data))
	decoder.CharsetReader = charsetReader

	var document struct {
		XMLName    xml.Name      `xml:"ValCurs"`
		Currencies []xmlCurrency `xml:"Valute"`
	}

	if err := decoder.Decode(&document); err != nil {
		return nil, fmt.Errorf("decode XML: %w", err)
	}

	if err := checkXMLTail(decoder); err != nil {
		return nil, err
	}

	currencies := make([]currency, 0, len(document.Currencies))

	for _, item := range document.Currencies {
		value, err := strconv.ParseFloat(strings.ReplaceAll(strings.TrimSpace(item.Value), ",", "."), 64)
		if err != nil {
			return nil, fmt.Errorf("parse value for %q: %w", item.CharCode, err)
		}

		if math.IsNaN(value) || math.IsInf(value, 0) {
			return nil, fmt.Errorf("%w for %q: %q", errInvalidValue, item.CharCode, item.Value)
		}

		currencies = append(currencies, currency{
			NumCode: item.NumCode, CharCode: item.CharCode, Value: value,
		})
	}

	return currencies, nil
}

func charsetReader(label string, input io.Reader) (io.Reader, error) {
	encoding, err := ianaindex.MIME.Encoding(label)
	if err != nil {
		return nil, fmt.Errorf("XML encoding %q: %w", label, err)
	}

	if encoding == nil {
		return nil, fmt.Errorf("%w: %q", errUnsupportedEncoding, label)
	}

	return transform.NewReader(input, encoding.NewDecoder()), nil
}

func checkXMLTail(decoder *xml.Decoder) error {
	for {
		token, err := decoder.Token()
		if errors.Is(err, io.EOF) {
			return nil
		}

		if err != nil {
			return fmt.Errorf("decode XML tail: %w", err)
		}

		switch token := token.(type) {
		case xml.CharData:
			if strings.TrimSpace(string(token)) != "" {
				return errXMLTrailingText
			}
		case xml.Comment, xml.ProcInst:
			// XML permits comments and processing instructions after the root.
		default:
			return errXMLTrailingData
		}
	}
}

func writeCurrencies(path string, currencies []currency) error {
	data, err := json.MarshalIndent(currencies, "", "    ")
	if err != nil {
		return fmt.Errorf("encode JSON: %w", err)
	}

	if err := os.MkdirAll(filepath.Dir(path), outputDirectoryMode); err != nil {
		return fmt.Errorf("create output directory: %w", err)
	}

	if err := os.WriteFile(path, append(data, '\n'), outputFileMode); err != nil {
		return fmt.Errorf("write JSON: %w", err)
	}

	return nil
}
