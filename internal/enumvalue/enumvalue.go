// Package enumvalue says whether a value of an enum is of the type of its
// field. The validator asks it at each value, and the SQL generator before it
// writes the value as a literal, so the two answers agree (ADR-268). The
// forms are patterns, so each answer depends on the text of the value alone.
package enumvalue

import (
	"fmt"
	"math/big"
	"regexp"
	"strconv"
	"strings"
	"time"
)

var (
	number  = regexp.MustCompile(`^-?[0-9]+(\.[0-9]+)?([eE][+-]?[0-9]{1,3})?$`)
	date    = regexp.MustCompile(`^[0-9]{4}-[0-9]{2}-[0-9]{2}$`)
	clock   = regexp.MustCompile(`^([01][0-9]|2[0-3]):[0-5][0-9]:[0-5][0-9](\.[0-9]+)?$`)
	instant = regexp.MustCompile(`^[0-9]{4}-[0-9]{2}-[0-9]{2}T([01][0-9]|2[0-3]):[0-5][0-9]:[0-5][0-9](\.[0-9]+)?(Z|[+-]([01][0-9]|2[0-3]):[0-5][0-9])$`)
	uuid    = regexp.MustCompile(`^[0-9A-Fa-f]{8}(-[0-9A-Fa-f]{4}){3}-[0-9A-Fa-f]{12}$`)
	base64  = regexp.MustCompile(`^([A-Za-z0-9+/]{4})*([A-Za-z0-9+/]{2}==|[A-Za-z0-9+/]{3}=)?$`)

	// Duration is an ISO 8601 duration, with its weeks, years, months, days,
	// hours, minutes, seconds and fraction of a second as groups.
	Duration = regexp.MustCompile(`^P(?:([0-9]+)W|(?:([0-9]+)Y)?(?:([0-9]+)M)?(?:([0-9]+)D)?(?:T(?:([0-9]+)H)?(?:([0-9]+)M)?(?:([0-9]+)(\.[0-9]+)?S)?)?)$`)
)

// Field is what the type of a field says of its values.
type Field struct {
	Type, Format string
	Precision    *int // of a decimal
	Scale        int
}

// Wrong says why no field of the type can hold a value, "is not a date, such
// as 2026-01-31", or "". It is "" too where the design does not say how a
// value is written, such as format binary.
func (f Field) Wrong(v string) string {
	switch {
	case f.Type == "boolean":
		if v != "true" && v != "false" {
			return "is not true or false"
		}
	case f.Type == "number":
		if _, err := strconv.ParseFloat(v, 64); err != nil || !number.MatchString(v) {
			return "is not a number"
		}
	case f.Type == "integer", f.Type == "string" && (f.Format == "int64" || f.Format == "uint64"):
		n, ok := Whole(v)
		if !ok || !fits(n, f.Format) {
			if f.Format == "" {
				return "is not an integer"
			}
			return "is not an " + f.Format
		}
	case f.Type != "string":
	case f.Format == "decimal" && f.Precision != nil:
		if !number.MatchString(v) {
			return "is not a decimal"
		}
		r, _ := new(big.Rat).SetString(v)
		ten := big.NewInt(10)
		units := r.Mul(r, new(big.Rat).SetInt(new(big.Int).Exp(ten, big.NewInt(int64(f.Scale)), nil)))
		if !units.IsInt() || units.Num().CmpAbs(new(big.Int).Exp(ten, big.NewInt(int64(*f.Precision)), nil)) >= 0 {
			return fmt.Sprintf("is not a decimal of %d digits with %d after the point", *f.Precision, f.Scale)
		}
	case f.Format == "date":
		if !isDate(v) {
			return "is not a date, such as 2026-01-31"
		}
	case f.Format == "time":
		if !clock.MatchString(v) {
			return "is not a time of day, such as 15:04:05"
		}
	case f.Format == "date-time":
		if _, ok := Instant(v); !ok {
			return "is not a date-time with its offset, such as 2026-01-31T09:00:00Z"
		}
	case f.Format == "duration":
		if !Duration.MatchString(v) || strings.HasSuffix(v, "P") || strings.HasSuffix(v, "T") {
			return "is not an ISO 8601 duration, such as P7D or PT36H"
		}
	case f.Format == "uuid":
		if !uuid.MatchString(v) {
			return "is not a UUID"
		}
	case f.Format == "byte":
		if !base64.MatchString(v) {
			return "is not base64"
		}
	}
	return ""
}

// Whole reads a whole number, also in another writing, such as 2.0 and 1e3.
func Whole(v string) (*big.Int, bool) {
	if !number.MatchString(v) {
		return nil, false
	}
	r, ok := new(big.Rat).SetString(v)
	if !ok || !r.IsInt() {
		return nil, false
	}
	return r.Num(), true
}

// Instant reads a date-time with its offset. A time.Parse on its own takes an
// hour of one digit and a comma before the fraction too.
func Instant(v string) (time.Time, bool) {
	at, err := time.Parse(time.RFC3339Nano, v)
	return at, err == nil && instant.MatchString(v)
}

func isDate(v string) bool {
	_, err := time.Parse("2006-01-02", v)
	return err == nil && date.MatchString(v)
}

// fits reports whether a whole number is one of an integer format.
func fits(n *big.Int, format string) bool {
	switch format {
	case "int32":
		return n.IsInt64() && n.Int64() == int64(int32(n.Int64()))
	case "uint64":
		return n.IsUint64()
	}
	return n.IsInt64()
}
