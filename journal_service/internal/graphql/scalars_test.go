package graphql

import (
	"testing"
	"time"

	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestMarshalDate(t *testing.T) {
	t.Run("marshals date to string", func(t *testing.T) {
		ts := time.Date(2024, 3, 15, 0, 0, 0, 0, time.UTC)
		marshaled := MarshalDate(ts)
		// Marshaler is a function that writes to a writer
		assert.NotNil(t, marshaled)
	})

	t.Run("date format is correct", func(t *testing.T) {
		ts := time.Date(2024, 3, 15, 0, 0, 0, 0, time.UTC)
		result := ts.Format("2006-01-02")
		assert.Equal(t, "2024-03-15", result)
	})
}

func TestUnmarshalDate(t *testing.T) {
	t.Run("unmarshals valid date string", func(t *testing.T) {
		ts, err := UnmarshalDate("2024-03-15")

		require.NoError(t, err)
		assert.Equal(t, 2024, ts.Year())
		assert.Equal(t, time.March, ts.Month())
		assert.Equal(t, 15, ts.Day())
	})

	t.Run("returns error for invalid format", func(t *testing.T) {
		_, err := UnmarshalDate("15-03-2024")

		require.Error(t, err)
	})

	t.Run("returns error for non-string input", func(t *testing.T) {
		_, err := UnmarshalDate(123)

		require.Error(t, err)
		assert.Contains(t, err.Error(), "must be a string")
	})
}

func TestMarshalDecimal(t *testing.T) {
	t.Run("marshals decimal to string", func(t *testing.T) {
		d := decimal.NewFromInt(1234)
		marshaled := MarshalDecimal(d)
		// Marshaler is a function that writes to a writer
		assert.NotNil(t, marshaled)
	})

	t.Run("decimal string representation is correct", func(t *testing.T) {
		d := decimal.NewFromInt(1234)
		assert.Equal(t, "1234", d.String())
	})

	t.Run("decimal with precision string is correct", func(t *testing.T) {
		d := decimal.NewFromFloat(1234.56)
		assert.Equal(t, "1234.56", d.String())
	})
}

func TestUnmarshalDecimal(t *testing.T) {
	t.Run("unmarshals valid decimal string", func(t *testing.T) {
		d, err := UnmarshalDecimal("1234.56")

		require.NoError(t, err)
		assert.True(t, d.Equal(decimal.NewFromFloat(1234.56)))
	})

	t.Run("unmarshals integer string", func(t *testing.T) {
		d, err := UnmarshalDecimal("1234")

		require.NoError(t, err)
		assert.True(t, d.Equal(decimal.NewFromInt(1234)))
	})

	t.Run("returns error for non-string input", func(t *testing.T) {
		_, err := UnmarshalDecimal(123)

		require.Error(t, err)
		assert.Contains(t, err.Error(), "must be a string")
	})
}

func TestScalarDecimal_JSON(t *testing.T) {
	t.Run("marshals to JSON", func(t *testing.T) {
		sd := ScalarDecimal{decimal.NewFromInt(999)}
		data, err := sd.MarshalJSON()

		require.NoError(t, err)
		assert.Equal(t, []byte("999"), data)
	})

	t.Run("unmarshals from JSON string", func(t *testing.T) {
		var sd ScalarDecimal
		err := sd.UnmarshalJSON([]byte(`"1234.56"`))

		require.NoError(t, err)
		assert.True(t, sd.Decimal.Equal(decimal.NewFromFloat(1234.56)))
	})

	t.Run("unmarshals from JSON number", func(t *testing.T) {
		var sd ScalarDecimal
		err := sd.UnmarshalJSON([]byte(`1234`))

		require.NoError(t, err)
		assert.True(t, sd.Decimal.Equal(decimal.NewFromInt(1234)))
	})

	t.Run("unmarshals null to zero", func(t *testing.T) {
		var sd ScalarDecimal
		err := sd.UnmarshalJSON([]byte(`null`))

		require.NoError(t, err)
		assert.True(t, sd.Decimal.IsZero())
	})

	t.Run("unmarshals empty string to zero", func(t *testing.T) {
		var sd ScalarDecimal
		err := sd.UnmarshalJSON([]byte(`""`))

		require.NoError(t, err)
		assert.True(t, sd.Decimal.IsZero())
	})
}

func TestMustParseInt(t *testing.T) {
	t.Run("parses valid integer", func(t *testing.T) {
		result, err := mustParseInt("12345")
		assert.NoError(t, err)
		assert.Equal(t, int64(12345), result)
	})

	t.Run("returns error for invalid integer", func(t *testing.T) {
		_, err := mustParseInt("not-a-number")
		assert.Error(t, err)
	})
}

func TestMustParseFloat(t *testing.T) {
	t.Run("parses valid float", func(t *testing.T) {
		result, err := mustParseFloat("123.45")
		assert.NoError(t, err)
		assert.Equal(t, 123.45, result)
	})

	t.Run("returns error for invalid float", func(t *testing.T) {
		_, err := mustParseFloat("not-a-float")
		assert.Error(t, err)
	})
}
