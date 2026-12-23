package currency

import (
	"encoding/xml"
	"fmt"
	"os"

	"golang.org/x/net/html/charset"
)

func Load(path string) ([]Currency, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open XML file: %w", err)
	}

	defer func() {
		_ = file.Close()
	}()

	decoder := xml.NewDecoder(file)
	decoder.CharsetReader = charset.NewReaderLabel

	rates := currencyRates{Currencies: []Currency{}}

	if err := decoder.Decode(&rates); err != nil {
		return nil, fmt.Errorf("decode XML file: %w", err)
	}

	return rates.Currencies, nil
}
