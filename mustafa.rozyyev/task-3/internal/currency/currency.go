package currency

import (
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"
)

var (
	errEmptyCurrencyValue   = errors.New("currency value is empty")
	errInvalidCurrencyValue = errors.New(
		"currency value must be a positive finite number",
	)
)

type CurrencyValue float64

func (value *CurrencyValue) UnmarshalText(text []byte) error {
	valueText := strings.ReplaceAll(strings.TrimSpace(string(text)), ",", ".")
	if valueText == "" {
		return errEmptyCurrencyValue
	}

	parsed, err := strconv.ParseFloat(valueText, 64)
	if err != nil {
		return fmt.Errorf("parse currency value: %w", err)
	}

	if parsed <= 0 || math.IsInf(parsed, 0) || math.IsNaN(parsed) {
		return errInvalidCurrencyValue
	}

	*value = CurrencyValue(parsed)

	return nil
}

type XMLRate struct {
	NumCode  int           `xml:"NumCode"`
	CharCode string        `xml:"CharCode"`
	Value    CurrencyValue `xml:"Value"`
}

type Rate struct {
	NumCode  int     `json:"num_code"`
	CharCode string  `json:"char_code"`
	Value    float64 `json:"value"`
}

func Convert(source []XMLRate) ([]Rate, error) {
	rates := make([]Rate, 0, len(source))

	for _, item := range source {
		charCode := strings.TrimSpace(item.CharCode)
		value := float64(item.Value)

		if value <= 0 || math.IsInf(value, 0) || math.IsNaN(value) {
			return nil, fmt.Errorf("invalid currency value for %s: %w", charCode, errInvalidCurrencyValue)
		}

		rates = append(rates, Rate{
			NumCode:  item.NumCode,
			CharCode: charCode,
			Value:    value,
		})
	}

	return rates, nil
}
