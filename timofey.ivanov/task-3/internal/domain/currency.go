package domain

import (
	"encoding/xml"
	"fmt"
	"strconv"
	"strings"
)

type Currency struct {
	NumCode  int     `json:"num_code"`
	CharCode string  `json:"char_code"`
	Value    float64 `json:"value"`
}

type Decimal float64

func (d *Decimal) UnmarshalXML(decoder *xml.Decoder, start xml.StartElement) error {
	var value string
	if err := decoder.DecodeElement(&value, &start); err != nil {
		return fmt.Errorf("decode element: %w", err) // <-- Исправлено: обернули ошибку (wrapcheck)
	}

	normalized := strings.ReplaceAll(value, ",", ".")

	parsed, err := strconv.ParseFloat(normalized, 64)
	if err != nil {
		return fmt.Errorf("parse decimal %q: %w", value, err)
	}

	*d = Decimal(parsed)

	return nil // <-- Исправлено: добавлена пустая строка перед return (nlreturn)
}

type ValuteXML struct {
	NumCode  int     `xml:"NumCode"`
	CharCode string  `xml:"CharCode"`
	Value    Decimal `xml:"Value"`
}

type ValCursXML struct {
	Valutes []ValuteXML `xml:"Valute"`
}
