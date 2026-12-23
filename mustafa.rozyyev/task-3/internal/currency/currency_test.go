package currency_test

import (
	"encoding/xml"
	"testing"

	"github.com/r-mustafa-03/task-3/internal/currency"
)

func TestCurrencyValueUnmarshalText(t *testing.T) {
	t.Parallel()

	var value currency.CurrencyValue
	if err := value.UnmarshalText([]byte(" 90,5432 ")); err != nil {
		t.Fatalf("UnmarshalText() error = %v", err)
	}

	if float64(value) != 90.5432 {
		t.Fatalf("UnmarshalText() = %v, want 90.5432", value)
	}
}

func TestCurrencyValueUnmarshalTextRejectsInvalidValue(t *testing.T) {
	t.Parallel()

	var value currency.CurrencyValue
	if err := value.UnmarshalText([]byte("not-a-number")); err == nil {
		t.Fatal("UnmarshalText() error = nil, want parsing error")
	}
}

func TestXMLRateUnmarshalRejectsInvalidValue(t *testing.T) {
	t.Parallel()

	tests := []string{"invalid", "", "0", "-1", "NaN", "+Inf"}

	for _, valueText := range tests {
		t.Run(valueText, func(t *testing.T) {
			t.Parallel()

			data := `<Valute><NumCode>840</NumCode><CharCode>USD</CharCode><Value>` +
				valueText + `</Value></Valute>`

			var rate currency.XMLRate

			if err := xml.Unmarshal([]byte(data), &rate); err == nil {
				t.Fatal("xml.Unmarshal() error = nil, want parsing error")
			}
		})
	}
}
