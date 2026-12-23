package cbr

import (
	"encoding/xml"
	"fmt"
	"os"
	"strings"

	"golang.org/x/net/html/charset"
)

func ParseXML(path string) ([]Currency, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("failed to open XML file: %w", err)
	}

	defer func() {
		_ = file.Close()
	}()

	decoder := xml.NewDecoder(file)
	decoder.CharsetReader = charset.NewReaderLabel

	var document xmlDocument

	if err := decoder.Decode(&document); err != nil {
		return nil, fmt.Errorf("failed to decode XML file: %w", err)
	}

	currencies := make([]Currency, 0, len(document.Valutes))

	for _, valute := range document.Valutes {
		parsedCurrency := Currency{
			NumCode:  valute.NumCode,
			CharCode: strings.TrimSpace(valute.CharCode),
			Value:    valute.Value,
		}
		currencies = append(currencies, parsedCurrency)
	}

	return currencies, nil
}
