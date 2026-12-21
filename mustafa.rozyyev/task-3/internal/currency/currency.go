package currency

import (
	"strconv"
	"strings"
)

type CurrencyValue float64

func (value *CurrencyValue) UnmarshalText(text []byte) error {
	valueText := strings.ReplaceAll(strings.TrimSpace(string(text)), ",", ".")

	parsed, err := strconv.ParseFloat(valueText, 64)
	if err != nil {
		return err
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

		rates = append(rates, Rate{
			NumCode:  item.NumCode,
			CharCode: charCode,
			Value:    float64(item.Value),
		})
	}

	return rates, nil
}
