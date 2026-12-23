package currency

import (
	"fmt"
	"strconv"
	"strings"
)

type Rate float64

func (rate *Rate) UnmarshalText(text []byte) error {
	valueText := strings.ReplaceAll(strings.TrimSpace(string(text)), ",", ".")

	value, err := strconv.ParseFloat(valueText, 64)
	if err != nil {
		return fmt.Errorf("parse currency value: %w", err)
	}

	*rate = Rate(value)

	return nil
}

type Currency struct {
	NumCode  int    `json:"num_code"  xml:"NumCode"`
	CharCode string `json:"char_code" xml:"CharCode"`
	Value    Rate   `json:"value"     xml:"Value"`
}

type currencyRates struct {
	Currencies []Currency `xml:"Valute"`
}
