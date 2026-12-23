package converter

import (
	"bytes"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"golang.org/x/net/html/charset"
)

const (
	directoryMode = 0o755
	fileMode      = 0o644
)

type Rate struct {
	Number int     `json:"num_code"`
	Code   string  `json:"char_code"`
	Value  float64 `json:"value"`
}

type xmlRate struct {
	Number int    `xml:"NumCode"`
	Code   string `xml:"CharCode"`
	Value  string `xml:"Value"`
}

type document struct {
	XMLName xml.Name  `xml:"ValCurs"`
	Rates   []xmlRate `xml:"Valute"`
}

func Read(path string) ([]Rate, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read currency XML: %w", err)
	}

	decoder := xml.NewDecoder(bytes.NewReader(data))
	decoder.CharsetReader = charset.NewReaderLabel

	var source document

	if err := decoder.Decode(&source); err != nil {
		return nil, fmt.Errorf("decode currency XML: %w", err)
	}

	rates := make([]Rate, 0, len(source.Rates))

	for _, entry := range source.Rates {
		text := strings.ReplaceAll(strings.TrimSpace(entry.Value), ",", ".")

		value, err := strconv.ParseFloat(text, 64)
		if err != nil {
			return nil, fmt.Errorf("parse value for %s: %w", entry.Code, err)
		}

		rates = append(rates, Rate{Number: entry.Number, Code: entry.Code, Value: value})
	}

	return rates, nil
}

func Write(path string, rates []Rate) error {
	sort.SliceStable(rates, func(i, j int) bool {
		return rates[i].Value > rates[j].Value
	})

	data, err := json.MarshalIndent(rates, "", "  ")
	if err != nil {
		return fmt.Errorf("encode currency JSON: %w", err)
	}

	if err := os.MkdirAll(filepath.Dir(path), directoryMode); err != nil {
		return fmt.Errorf("create output directory: %w", err)
	}

	if err := os.WriteFile(path, data, fileMode); err != nil {
		return fmt.Errorf("write currency JSON: %w", err)
	}

	return nil
}
