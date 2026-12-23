package xml

import (
	encodingxml "encoding/xml"
	"fmt"
	"os"
	"strconv"
	"strings"

	"golang.org/x/net/html/charset"
)

type Value float64

func (value *Value) UnmarshalText(text []byte) error {
	parsed, err := strconv.ParseFloat(strings.ReplaceAll(string(text), ",", "."), 64)
	if err != nil {
		return fmt.Errorf("parse value %q: %w", string(text), err)
	}

	*value = Value(parsed)

	return nil
}

type Currency struct {
	NumCode  int    `json:"num_code"`
	CharCode string `json:"char_code"`
	Value    Value  `json:"value"`
}

type valute struct {
	NumCode  int    `xml:"NumCode"`
	CharCode string `xml:"CharCode"`
	Value    Value  `xml:"Value"`
}

type rates struct {
	Valutes []valute `xml:"Valute"`
}

func Load(path string) ([]Currency, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open %q: %w", path, err)
	}

	defer func() {
		_ = file.Close()
	}()

	decoder := encodingxml.NewDecoder(file)
	decoder.CharsetReader = charset.NewReaderLabel

	var source rates

	if err := decoder.Decode(&source); err != nil {
		return nil, fmt.Errorf("decode %q: %w", path, err)
	}

	currencies := make([]Currency, 0, len(source.Valutes))

	for _, valute := range source.Valutes {
		currencies = append(currencies, Currency(valute))
	}

	return currencies, nil
}
