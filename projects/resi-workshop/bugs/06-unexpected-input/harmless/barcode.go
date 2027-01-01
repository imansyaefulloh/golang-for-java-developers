package barcode

import (
	"errors"
	"strconv"
	"strings"
)

// Pack makes one text of several fields.
func Pack(fields []string) string {
	var b strings.Builder
	for _, field := range fields {
		b.WriteString(strconv.Quote(field))
	}
	return b.String()
}

// Unpack returns the fields of a text from Pack.
func Unpack(text string) ([]string, error) {
	fields := []string{}
	for text != "" {
		quoted, err := strconv.QuotedPrefix(text)
		if err != nil {
			return nil, errors.New("this isn't from Pack")
		}
		field, err := strconv.Unquote(quoted)
		if err != nil {
			return nil, err
		}
		fields = append(fields, field)
		text = text[len(quoted):]
	}
	return fields, nil
}
