package enumvalue

import "testing"

func TestWrong(t *testing.T) {
	five, one := 5, 1
	for _, c := range []struct {
		field Field
		value string
		want  string // the start of the reason, or "" where the value is right
	}{
		{Field{Type: "boolean"}, "true", ""},
		{Field{Type: "boolean"}, "yes", "is not true or false"},
		{Field{Type: "number"}, "2.5e-3", ""},
		{Field{Type: "number"}, "1e999", "is not a number"},
		{Field{Type: "number"}, "+Inf", "is not a number"},
		{Field{Type: "integer"}, "1e3", ""},
		{Field{Type: "integer"}, "1.5", "is not an integer"},
		{Field{Type: "integer", Format: "int32"}, "-2147483648", ""},
		{Field{Type: "integer", Format: "int32"}, "2147483648", "is not an int32"},
		{Field{Type: "string", Format: "int64"}, "9223372036854775808", "is not an int64"},
		{Field{Type: "string", Format: "uint64"}, "18446744073709551615", ""},
		{Field{Type: "string", Format: "uint64"}, "-1", "is not an uint64"},
		{Field{Type: "string", Format: "decimal", Precision: &five, Scale: 2}, "1.500", ""},
		{Field{Type: "string", Format: "decimal", Precision: &five, Scale: 2}, "1.505", "is not a decimal of 5 digits with 2 after the point"},
		{Field{Type: "string", Format: "decimal", Precision: &one}, "10", "is not a decimal of 1 digits with 0 after the point"},
		{Field{Type: "string", Format: "decimal", Precision: &five}, "ten", "is not a decimal"},
		{Field{Type: "string", Format: "decimal"}, "ten", ""},
		{Field{Type: "string", Format: "date"}, "2028-02-29", ""},
		{Field{Type: "string", Format: "date"}, "2026-02-29", "is not a date, such as 2026-01-31"},
		{Field{Type: "string", Format: "time"}, "23:59:59.5", ""},
		{Field{Type: "string", Format: "time"}, "9:00:00", "is not a time of day, such as 15:04:05"},
		{Field{Type: "string", Format: "date-time"}, "2026-01-01T09:00:00+07:00", ""},
		{Field{Type: "string", Format: "date-time"}, "2026-01-01T09:00:00,5Z", "is not a date-time with its offset, such as 2026-01-31T09:00:00Z"},
		{Field{Type: "string", Format: "duration"}, "P1Y2M", ""},
		{Field{Type: "string", Format: "duration"}, "P1DT", "is not an ISO 8601 duration, such as P7D or PT36H"},
		{Field{Type: "string", Format: "uuid"}, "0B0E7F0A-1C1D-4E2F-8A3B-4C5D6E7F8A9B", ""},
		{Field{Type: "string", Format: "uuid"}, "north", "is not a UUID"},
		{Field{Type: "string", Format: "byte"}, "AQID", ""},
		{Field{Type: "string", Format: "byte"}, "AQ", "is not base64"},
		{Field{Type: "string", Format: "binary"}, "anything", ""},
		{Field{Type: "string"}, "anything", ""},
		{Field{Type: "array"}, "anything", ""},
	} {
		if got := c.field.Wrong(c.value); got != c.want {
			t.Errorf("%s %s, value %s: %q, want %q", c.field.Type, c.field.Format, c.value, got, c.want)
		}
	}
}
