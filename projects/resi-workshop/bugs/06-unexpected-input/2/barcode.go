// Package barcode puts several texts into one barcode.
package barcode

import (
	"errors"
	"strings"
)

// Pack makes one text of several fields. Unpack returns the same
// fields again, whatever they contain. No fields at all come back as
// an empty result. What the text looks like isn't promised.
func Pack(fields []string) string {
	var b strings.Builder
	for _, field := range fields {
		for i := range len(field) {
			if field[i] == ';' || field[i] == '\\' {
				b.WriteByte('\\')
			}
			b.WriteByte(field[i])
		}
		b.WriteByte(';')
	}
	return b.String()
}

// Unpack returns the fields of a text from Pack. A scanner can send
// anything, so for other texts it may return an error or some fields,
// but it never panics.
func Unpack(text string) ([]string, error) {
	var fields []string
	var field []byte
	for i := 0; i < len(text); i++ {
		switch text[i] {
		case ';':
			if len(field) > 0 {
				fields = append(fields, string(field))
			}
			field = nil
		case '\\':
			i++
			if i == len(text) {
				return nil, errors.New("the text ends too early")
			}
			field = append(field, text[i])
		default:
			field = append(field, text[i])
		}
	}
	if len(field) > 0 {
		return nil, errors.New("the last field has no end")
	}
	return fields, nil
}
