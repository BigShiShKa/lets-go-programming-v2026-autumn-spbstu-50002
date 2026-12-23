package currency

import (
	"errors"
	"fmt"
)

var errMissingCurrencyValue = errors.New("currency value is missing")

type Currency struct {
	NumCode  int     `json:"num_code"`
	CharCode string  `json:"char_code"`
	Value    float64 `json:"value"`
}

func ConvertCurrency(currency CurrencyXML) (Currency, error) {
	if currency.Value == nil {
		return Currency{}, errMissingCurrencyValue
	}

	return Currency{
		NumCode:  currency.NumCode,
		CharCode: currency.CharCode,
		Value:    float64(*currency.Value),
	}, nil
}

func ConvertCurrencies(source []CurrencyXML) ([]Currency, error) {
	currencies := make([]Currency, 0, len(source))

	for _, currencyXML := range source {
		currency, err := ConvertCurrency(currencyXML)
		if err != nil {
			return nil, fmt.Errorf("failed to convert currency: %w", err)
		}

		currencies = append(currencies, currency)
	}

	return currencies, nil
}
