package currency

type Currency struct {
	NumCode  int     `json:"num_code"`
	CharCode string  `json:"char_code"`
	Value    float64 `json:"value"`
}

func ConvertCurrencies(source []CurrencyXML) []Currency {
	currencies := make([]Currency, 0, len(source))

	for _, item := range source {
		currencies = append(currencies, Currency{
			NumCode:  item.NumCode,
			CharCode: item.CharCode,
			Value:    float64(item.Value),
		})
	}

	return currencies
}
