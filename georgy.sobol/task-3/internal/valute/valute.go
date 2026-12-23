package valute

import (
	"fmt"
	"strconv"
	"strings"
)

type Valute struct {
	NumCode  int    `json:"num_code"  xml:"NumCode"`
	CharCode string `json:"char_code" xml:"CharCode"`
	Value    Rate   `json:"value"     xml:"Value"`
}

type Rate float64

func (r *Rate) UnmarshalText(text []byte) error {
	valueStr := strings.ReplaceAll(strings.TrimSpace(string(text)), ",", ".")

	value, err := strconv.ParseFloat(valueStr, 64)
	if err != nil {
		return fmt.Errorf("failed to parse value: %w", err)
	}

	*r = Rate(value)

	return nil
}
