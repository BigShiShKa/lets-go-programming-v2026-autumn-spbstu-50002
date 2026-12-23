package parser

import (
	"encoding/xml"
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/kbnzhpp/task-3/src/currency"
	"golang.org/x/net/html/charset"
)

type CurrencyXML struct {
	NumCode  int     `xml:"NumCode"`
	CharCode string  `xml:"CharCode"`
	Value    xmlRate `xml:"Value"`
}

type CurrencyRatesXML struct {
	Currencies []CurrencyXML `xml:"Valute"`
}

type xmlRate float64

func (r *xmlRate) UnmarshalText(text []byte) error {
	raw := strings.ReplaceAll(strings.TrimSpace(string(text)), ",", ".")

	res, err := strconv.ParseFloat(raw, 64)
	if err != nil {
		return fmt.Errorf("failed to parse value: %w", err)
	}

	*r = xmlRate(res)

	return nil
}

func ParseXML(path string) ([]currency.Currency, error) {
	var rawXML CurrencyRatesXML

	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read XML file: %w", err)
	}

	defer func() {
		_ = file.Close()
	}()

	decoder := xml.NewDecoder(file)
	decoder.CharsetReader = charset.NewReaderLabel

	if err := decoder.Decode(&rawXML); err != nil {
		return nil, fmt.Errorf("failed to decode XML: %w", err)
	}

	rates := make([]currency.Currency, 0, len(rawXML.Currencies))

	for _, item := range rawXML.Currencies {
		rates = append(rates, currency.Currency{
			NumCode:  item.NumCode,
			CharCode: item.CharCode,
			Value:    currency.Rate(item.Value),
		})
	}

	return rates, nil
}
