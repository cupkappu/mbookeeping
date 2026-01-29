package graphql

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/99designs/gqlgen/graphql"
	"github.com/shopspring/decimal"
)

func MarshalDate(t time.Time) graphql.Marshaler {
	return graphql.MarshalString(t.Format("2006-01-02"))
}

func UnmarshalDate(v interface{}) (time.Time, error) {
	s, ok := v.(string)
	if !ok {
		return time.Time{}, fmt.Errorf("Date must be a string")
	}
	return time.Parse("2006-01-02", s)
}

type ScalarDecimal struct {
	decimal.Decimal
}

func MarshalDecimal(d decimal.Decimal) graphql.Marshaler {
	return graphql.MarshalString(d.String())
}

func UnmarshalDecimal(v interface{}) (decimal.Decimal, error) {
	s, ok := v.(string)
	if !ok {
		return decimal.Zero, fmt.Errorf("Decimal must be a string")
	}
	return decimal.NewFromString(s)
}

func (d ScalarDecimal) MarshalJSON() ([]byte, error) {
	return []byte(d.String()), nil
}

func (d *ScalarDecimal) UnmarshalJSON(data []byte) error {
	s := string(data)
	s = strings.Trim(s, `"`)
	if s == "" || s == "null" {
		*d = ScalarDecimal{decimal.Zero}
		return nil
	}
	val, err := decimal.NewFromString(s)
	if err != nil {
		return err
	}
	*d = ScalarDecimal{val}
	return nil
}

// Helper functions for strconv operations
func mustParseInt(s string) int64 {
	i, err := strconv.ParseInt(s, 10, 64)
	if err != nil {
		panic(err)
	}
	return i
}

func mustParseFloat(s string) float64 {
	f, err := strconv.ParseFloat(s, 64)
	if err != nil {
		panic(err)
	}
	return f
}
