package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"testing"
)

func TestRunConvertsAndSorts(t *testing.T) {
	t.Parallel()
	directory := t.TempDir()
	input := filepath.Join(directory, "input.xml")
	output := filepath.Join(directory, "nested", "result.json")
	// Nominal and VunitRate must not change the ordering by Value.
	source := `<?xml version="1.0" encoding="windows-1251"?>
<ValCurs>
<Valute><NumCode>036</NumCode><CharCode>AUD</CharCode>
<Nominal>1</Nominal><Name>` + "\xc0\xe2\xf1\xf2\xf0\xe0\xeb\xe8\xff" + `</Name>
<Value>16,0102</Value></Valute>
<Valute><NumCode>392</NumCode><CharCode>JPY</CharCode>
<Nominal>100</Nominal><Value>23,1527</Value>
<VunitRate>0,231527</VunitRate></Valute>
<Valute><NumCode>826</NumCode><CharCode>GBP</CharCode><Value>43,8254</Value></Valute>
</ValCurs>`
	writeTestFile(t, input, source)
	config := writeTestConfig(t, directory, input, output)

	if err := run([]string{"--config=" + config}); err != nil {
		t.Fatal(err)
	}

	contents, err := os.ReadFile(output)
	if err != nil {
		t.Fatal(err)
	}

	var got []map[string]any

	if err := json.Unmarshal(contents, &got); err != nil {
		t.Fatal(err)
	}

	want := []map[string]any{
		{"num_code": float64(826), "char_code": "GBP", "value": 43.8254},
		{"num_code": float64(392), "char_code": "JPY", "value": 23.1527},
		{"num_code": float64(36), "char_code": "AUD", "value": 16.0102},
	}

	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %s; want only the three required fields in descending numeric order", contents)
	}
}

func TestRunReplacesOutputWithEmptyArray(t *testing.T) {
	t.Parallel()
	directory := t.TempDir()
	input := filepath.Join(directory, "input.xml")
	output := filepath.Join(directory, "output.json")

	writeTestFile(t, input, `<?xml version="1.0" encoding="UTF-8"?><ValCurs></ValCurs>`)
	writeTestFile(t, output, "old output that must be fully replaced")
	config := writeTestConfig(t, directory, input, output)

	if err := run([]string{"-config", config}); err != nil {
		t.Fatal(err)
	}

	contents, err := os.ReadFile(output)
	if err != nil {
		t.Fatal(err)
	}

	if strings.TrimSpace(string(contents)) != "[]" {
		t.Fatalf("expected [], got %s", contents)
	}
}

func TestRunRejectsInvalidInput(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name   string
		config string
		xml    string
	}{
		{name: "missing XML", config: "", xml: ""},
		{name: "invalid YAML", config: "input-file: [", xml: ""},
		{name: "missing fields", config: "{}", xml: ""},
		{name: "invalid XML", config: "", xml: "<ValCurs><Valute>"},
		{name: "wrong root", config: "", xml: "<other/>"},
		{name: "missing value", config: "", xml: "<ValCurs><Valute/></ValCurs>"},
		{name: "invalid numeric code", config: "", xml: "<ValCurs><Valute><NumCode>abc</NumCode></Valute></ValCurs>"},
		{
			name:   "invalid value",
			config: "",
			xml: "<ValCurs><Valute><NumCode>840</NumCode><CharCode>USD</CharCode>" +
				"<Value>bad</Value></Valute></ValCurs>",
		},
		{
			name:   "nonfinite value",
			config: "",
			xml: "<ValCurs><Valute><NumCode>840</NumCode><CharCode>USD</CharCode>" +
				"<Value>NaN</Value></Valute></ValCurs>",
		},
		{name: "unknown encoding", config: "", xml: `<?xml version="1.0" encoding="unknown"?><ValCurs/>`},
		{name: "second root", config: "", xml: "<ValCurs/><ValCurs/>"},
		{name: "trailing garbage", config: "", xml: "<ValCurs/>garbage"},
	}

	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			directory := t.TempDir()
			input := filepath.Join(directory, "input.xml")
			output := filepath.Join(directory, "output.json")

			if test.xml != "" {
				writeTestFile(t, input, test.xml)
			}

			config := writeTestConfig(t, directory, input, output)

			if test.config != "" {
				writeTestFile(t, config, test.config)
			}

			if err := run([]string{"-config", config}); err == nil {
				t.Fatal("expected an error")
			}

			if _, err := os.Stat(output); !os.IsNotExist(err) {
				t.Fatalf("invalid input must not create output: %v", err)
			}
		})
	}
}

func TestRunRejectsMissingConfig(t *testing.T) {
	t.Parallel()

	for _, args := range [][]string{nil, {"-config", filepath.Join(t.TempDir(), "missing.yaml")}, {"-unknown"}} {
		if err := run(args); err == nil {
			t.Fatalf("expected an error for %v", args)
		}
	}
}

func TestRunReportsOutputFailure(t *testing.T) {
	t.Parallel()
	directory := t.TempDir()
	input := filepath.Join(directory, "input.xml")
	writeTestFile(t, input, "<ValCurs/>")

	blocker := filepath.Join(directory, "file")
	writeTestFile(t, blocker, "not a directory")
	config := writeTestConfig(t, directory, input, filepath.Join(blocker, "output.json"))

	if err := run([]string{"-config", config}); err == nil {
		t.Fatal("expected output directory error")
	}
}

func writeTestConfig(t *testing.T, directory, input, output string) string {
	t.Helper()

	path := filepath.Join(directory, "config.yaml")
	contents := "input-file: " + strconv.Quote(filepath.ToSlash(input)) + "\n" +
		"output-file: " + strconv.Quote(filepath.ToSlash(output)) + "\n"
	writeTestFile(t, path, contents)

	return path
}

func writeTestFile(t *testing.T, path, contents string) {
	t.Helper()

	if err := os.WriteFile(path, []byte(contents), 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestRunPreservesEmptyHistoricalCodes(t *testing.T) {
	t.Parallel()
	directory := t.TempDir()
	input := filepath.Join(directory, "input.xml")
	output := filepath.Join(directory, "output.json")
	// Historical CBR data and official course case 3 contain this record.
	writeTestFile(t, input, "<ValCurs><Valute><NumCode></NumCode><CharCode></CharCode>"+
		"<Value>0,6400</Value></Valute></ValCurs>")

	config := writeTestConfig(t, directory, input, output)

	if err := run([]string{"-config", config}); err != nil {
		t.Fatal(err)
	}

	contents, err := os.ReadFile(output)
	if err != nil {
		t.Fatal(err)
	}

	var got []map[string]any

	if err := json.Unmarshal(contents, &got); err != nil {
		t.Fatal(err)
	}

	want := []map[string]any{{"num_code": float64(0), "char_code": "", "value": 0.64}}

	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %s; historical records with empty codes must be preserved", contents)
	}
}
