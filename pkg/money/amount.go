package money

import (
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

const (
	maxCents      int64 = 99999999999999
	amountPattern       = `^[+-]?[0-9]+(?:\.[0-9]{1,2})?$`
)

var (
	amountRegexp = regexp.MustCompile(amountPattern)
	ErrInvalid   = errors.New("金额必须为非零数字，最多保留两位小数")
)

// Amount stores money as signed integer cents.
type Amount int64

func Parse(value string) (Amount, error) {
	value = strings.TrimSpace(value)
	if value == "" || !amountRegexp.MatchString(value) {
		return 0, ErrInvalid
	}

	negative := false
	switch value[0] {
	case '-':
		negative = true
		value = value[1:]
	case '+':
		value = value[1:]
	}

	integerPart, fractionalPart := value, "0"
	if dot := strings.IndexByte(value, '.'); dot >= 0 {
		integerPart = value[:dot]
		fractionalPart = value[dot+1:]
	}

	yuan, err := strconv.ParseInt(integerPart, 10, 64)
	if err != nil {
		return 0, ErrInvalid
	}
	if len(fractionalPart) == 1 {
		fractionalPart += "0"
	}
	cents, err := strconv.ParseInt(fractionalPart, 10, 64)
	if err != nil {
		return 0, ErrInvalid
	}

	total := yuan*100 + cents
	if negative {
		total = -total
	}
	if total == 0 || total > maxCents || total < -maxCents {
		return 0, ErrInvalid
	}

	return Amount(total), nil
}

func (a Amount) Cents() int64 {
	return int64(a)
}

func (a Amount) String() string {
	sign := ""
	cents := a.Cents()
	if cents < 0 {
		sign = "-"
		cents = -cents
	}
	return fmt.Sprintf("%s%d.%02d", sign, cents/100, cents%100)
}

func (a Amount) MarshalJSON() ([]byte, error) {
	return json.Marshal(a.String())
}

func (a *Amount) UnmarshalJSON(data []byte) error {
	var text string
	if err := json.Unmarshal(data, &text); err == nil {
		parsed, parseErr := Parse(text)
		if parseErr != nil {
			return parseErr
		}
		*a = parsed
		return nil
	}

	var number float64
	if err := json.Unmarshal(data, &number); err != nil {
		return ErrInvalid
	}
	parsed, err := Parse(strconv.FormatFloat(number, 'f', 2, 64))
	if err != nil {
		return err
	}
	*a = parsed
	return nil
}
