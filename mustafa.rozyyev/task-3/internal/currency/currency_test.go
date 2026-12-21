package currency

import (
	"encoding/xml"
	"strings"
	"testing"
)

func TestCurrencyValueUnmarshalText(t *testing.T) {
	t.Parallel()

	var value CurrencyValue
	if err := value.UnmarshalText([]byte(" 90,5432 ")); err != nil {
		t.Fatalf("UnmarshalText() error = %v", err)
	}

	if float64(value) != 90.5432 {
		t.Fatalf("UnmarshalText() = %v, want 90.5432", value)
	}
}

func TestCurrencyValueUnmarshalTextRejectsInvalidValue(t *testing.T) {
	t.Parallel()

	var value CurrencyValue
	if err := value.UnmarshalText([]byte("not-a-number")); err == nil {
		t.Fatal("UnmarshalText() error = nil, want parsing error")
	}
}

func TestXMLRateUnmarshalRejectsInvalidValue(t *testing.T) {
	t.Parallel()

	data := `<Valute><NumCode>840</NumCode><CharCode>USD</CharCode><Value>invalid</Value></Valute>`
	var rate XMLRate

	err := xml.Unmarshal([]byte(data), &rate)
	if err == nil {
		t.Fatal("xml.Unmarshal() error = nil, want parsing error")
	}
	if !strings.Contains(err.Error(), "invalid syntax") {
		t.Fatalf("xml.Unmarshal() error = %v, want parsing error", err)
	}
}
