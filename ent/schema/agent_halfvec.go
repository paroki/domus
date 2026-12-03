package schema

import (
	"database/sql/driver"
	"fmt"
	"math"
	"strconv"
	"strings"
)

// Halfvec stores a pgvector halfvec vector as a slice of float32 values.
type Halfvec []float32

// Value formats Halfvec as a PostgreSQL halfvec text literal (e.g. "[0.1,0.2]").
func (h Halfvec) Value() (driver.Value, error) {
	if h == nil {
		return nil, nil
	}
	var b strings.Builder
	b.Grow(len(h)*8 + 2)
	b.WriteByte('[')
	for i, v := range h {
		if math.IsNaN(float64(v)) || math.IsInf(float64(v), 0) {
			return nil, fmt.Errorf("invalid halfvec float at index %d", i)
		}
		if i > 0 {
			b.WriteByte(',')
		}
		b.WriteString(strconv.FormatFloat(float64(v), 'g', -1, 32))
	}
	b.WriteByte(']')
	return b.String(), nil
}

// Scan parses a PostgreSQL halfvec text literal into Halfvec.
func (h *Halfvec) Scan(src any) error {
	if src == nil {
		*h = nil
		return nil
	}
	var raw string
	switch v := src.(type) {
	case string:
		raw = v
	case []byte:
		raw = string(v)
	default:
		return fmt.Errorf("unsupported Halfvec scan type %T", src)
	}
	raw = strings.TrimSpace(raw)
	if raw == "" || raw == "[]" {
		*h = Halfvec{}
		return nil
	}
	raw = strings.TrimPrefix(raw, "[")
	raw = strings.TrimSuffix(raw, "]")
	parts := strings.Split(raw, ",")
	out := make(Halfvec, len(parts))
	for i, p := range parts {
		f, err := strconv.ParseFloat(strings.TrimSpace(p), 32)
		if err != nil {
			return fmt.Errorf("parse halfvec element %d: %w", i, err)
		}
		out[i] = float32(f)
	}
	*h = out
	return nil
}
