package currency

import (
	"fmt"
	"strconv"
	"strings"
)

type RateValue float64

func (v *RateValue) UnmarshalText(text []byte) error {
	str := strings.ReplaceAll(string(text), ",", ".")

	f, err := strconv.ParseFloat(str, 64)
	if err != nil {
		return fmt.Errorf("invalid rate value: %w", err)
	}

	*v = RateValue(f)

	return nil
}

type Currency struct {
	NumCode  int     `json:"num_code"`
	CharCode string  `json:"char_code"`
	Value    float64 `json:"value"`
}

func ConvertData(source []XMLCurrency) ([]Currency, error) {
	result := make([]Currency, 0, len(source))

	for _, item := range source {
		result = append(result, Currency{
			NumCode:  item.NumCode,
			CharCode: item.CharCode,
			Value:    float64(item.Value),
		})
	}

	return result, nil
}
