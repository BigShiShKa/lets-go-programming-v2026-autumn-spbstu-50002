package cbr

import (
	"fmt"
	"strconv"
	"strings"
)

type CurrencyValue float64

func (v *CurrencyValue) UnmarshalText(text []byte) error {
	rawStr := strings.TrimSpace(string(text))
	if rawStr == "" {
		*v = 0

		return nil
	}

	raw := strings.ReplaceAll(rawStr, ",", ".")

	parsed, err := strconv.ParseFloat(raw, 64)
	if err != nil {
		return fmt.Errorf("failed to parse currency value %q: %w", string(text), err)
	}

	*v = CurrencyValue(parsed)

	return nil
}

type Currency struct {
	NumCode  int           `json:"num_code"`
	CharCode string        `json:"char_code"`
	Value    CurrencyValue `json:"value"`
}

type xmlDocument struct {
	Valutes []xmlValute `xml:"Valute"`
}

type xmlValute struct {
	NumCode  int           `xml:"NumCode"`
	CharCode string        `xml:"CharCode"`
	Value    CurrencyValue `xml:"Value"`
}
