package currency

import (
	"encoding/xml"
	"fmt"
	"os"
	"strconv"
	"strings"

	"golang.org/x/net/html/charset"
)

type Value float64

func (v *Value) UnmarshalText(text []byte) error {
	s := strings.ReplaceAll(strings.TrimSpace(string(text)), ",", ".")

	f, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return fmt.Errorf("parse value %q: %w", text, err)
	}

	*v = Value(f)

	return nil
}

type ValuteXML struct {
	NumCode  int    `xml:"NumCode"`
	CharCode string `xml:"CharCode"`
	Value    Value  `xml:"Value"`
}

type valCurs struct {
	Valutes []ValuteXML `xml:"Valute"`
}

func ReadXML(path string) ([]ValuteXML, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("cannot open xml: %w", err)
	}

	defer func() {
		_ = file.Close()
	}()

	var curs valCurs

	decoder := xml.NewDecoder(file)
	decoder.CharsetReader = charset.NewReaderLabel

	err = decoder.Decode(&curs)
	if err != nil {
		return nil, fmt.Errorf("cannot decode xml: %w", err)
	}

	return curs.Valutes, nil
}
