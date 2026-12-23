package currency

import (
	"encoding/xml"
	"fmt"
	"os"
	"strconv"
	"strings"

	"golang.org/x/net/html/charset"
)

type Rate float64

func (r *Rate) UnmarshalText(text []byte) error {
	// Меняем запятую на точку для strconv.ParseFloat
	normalized := strings.ReplaceAll(string(text), ",", ".")

	val, err := strconv.ParseFloat(normalized, 64)
	if err != nil {
		return fmt.Errorf("parse float: %w", err)
	}

	*r = Rate(val)

	return nil
}

type CurrencyXML struct {
	NumCode  int    `xml:"NumCode"`
	CharCode string `xml:"CharCode"`
	Value    Rate   `xml:"Value"`
}

type CurrencyRatesXML struct {
	Currencies []CurrencyXML `xml:"Valute"`
}

func LoadXML(path string) (*CurrencyRatesXML, error) {
	if file, err := os.Open(path); err != nil {
		return nil, fmt.Errorf("open XML file: %w", err)
	} else {
		defer func() {
			_ = file.Close()
		}()

		decoder := xml.NewDecoder(file)
		decoder.CharsetReader = charset.NewReaderLabel

		var rates CurrencyRatesXML
		if err := decoder.Decode(&rates); err != nil {
			return nil, fmt.Errorf("decode XML: %w", err)
		}

		return &rates, nil
	}
}
