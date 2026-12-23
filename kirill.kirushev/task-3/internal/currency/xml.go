package currency

import (
	"encoding/xml"
	"fmt"
	"os"
	"strconv"
	"strings"

	"golang.org/x/net/html/charset"
)

type CurrencyValue float64

type CurrencyXML struct {
	NumCode  int            `xml:"NumCode"`
	CharCode string         `xml:"CharCode"`
	Value    *CurrencyValue `xml:"Value"`
}

type CurrencyRatesXML struct {
	Currencies []CurrencyXML `xml:"Valute"`
}

func (v *CurrencyValue) UnmarshalText(text []byte) error {
	value := strings.ReplaceAll(string(text), ",", ".")

	parsedValue, err := strconv.ParseFloat(value, 64)
	if err != nil {
		return fmt.Errorf("failed to parse currency value: %w", err)
	}

	*v = CurrencyValue(parsedValue)

	return nil
}

func LoadCurrencies(path string) (CurrencyRatesXML, error) {
	file, err := os.Open(path)
	if err != nil {
		return CurrencyRatesXML{}, fmt.Errorf("failed to open XML file: %w", err)
	}

	defer func() {
		_ = file.Close()
	}()

	decoder := xml.NewDecoder(file)
	decoder.CharsetReader = charset.NewReaderLabel

	var rates CurrencyRatesXML

	if err := decoder.Decode(&rates); err != nil {
		return CurrencyRatesXML{}, fmt.Errorf("failed to decode XML: %w", err)
	}

	return rates, nil
}
