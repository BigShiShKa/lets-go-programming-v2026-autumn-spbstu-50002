package currency

import (
	"bytes"
	"encoding/xml"
	"fmt"
	"os"
	"strconv"
	"strings"

	"golang.org/x/net/html/charset"
)

type xmlDocument struct {
	XMLName xml.Name    `xml:"ValCurs"`
	Valutes []xmlValute `xml:"Valute"`
}

type currencyValue float64

func (v *currencyValue) UnmarshalText(data []byte) error {
	rawValue := strings.ReplaceAll(strings.TrimSpace(string(data)), ",", ".")

	value, err := strconv.ParseFloat(rawValue, 64)
	if err != nil {
		return fmt.Errorf("invalid currency value %q: %w", rawValue, err)
	}

	*v = currencyValue(value)

	return nil
}

type xmlValute struct {
	NumCode  int           `xml:"NumCode"`
	CharCode string        `xml:"CharCode"`
	Value    currencyValue `xml:"Value"`
}

func ParseXML(path string) ([]Currency, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read XML: %w", err)
	}

	decoder := xml.NewDecoder(bytes.NewReader(data))
	decoder.CharsetReader = charset.NewReaderLabel

	var document xmlDocument

	if err := decoder.Decode(&document); err != nil {
		return nil, fmt.Errorf("failed to decode XML: %w", err)
	}

	currencies := make([]Currency, 0, len(document.Valutes))

	for _, valute := range document.Valutes {
		currencies = append(currencies, Currency{
			NumCode:  valute.NumCode,
			CharCode: strings.TrimSpace(valute.CharCode),
			Value:    float64(valute.Value),
		})
	}

	return currencies, nil
}
