package parcel

import (
	"fmt"
	"strings"
)

// Label is what is printed on a parcel.
type Label struct {
	Number   string
	From, To Address
	Grams    int
	Express  bool
}

const labelWidth = 32

// Text returns the label for a printer with 32 characters in a line.
func (l Label) Text() string {
	service := "STANDARD"
	if l.Express {
		service = "EXPRESS"
	}
	line := strings.Repeat("-", labelWidth) + "\n"

	var b strings.Builder
	writeRow(&b, l.Number, service)
	b.WriteString(line)
	writeAddress(&b, "From", l.From)
	writeAddress(&b, "To", l.To)
	b.WriteString(line)
	writeRow(&b, "Weight", weight(l.Grams))
	return b.String()
}

// weight returns grams below one kilogram, because 49 g would be 0.0 kg.
func weight(grams int) string {
	if grams < 1000 {
		return fmt.Sprintf("%d g", grams)
	}
	return fmt.Sprintf("%.1f kg", float64(grams)/1000)
}

// writeRow puts one text on the left and the other one on the right.
func writeRow(b *strings.Builder, left, right string) {
	fmt.Fprintf(b, "%s%*s\n", left, labelWidth-len(left), right)
}

func writeAddress(b *strings.Builder, title string, a Address) {
	const indent = 6
	fmt.Fprintf(b, "%-*s%s\n", indent, title, cut(a.Name, labelWidth-indent))
	for _, line := range a.Lines {
		fmt.Fprintf(b, "%*s%s\n", indent, "", cut(line, labelWidth-indent))
	}
}

// cut shortens a text to a number of characters.
func cut(text string, most int) string {
	characters := []rune(text)
	if len(characters) <= most {
		return text
	}
	return string(characters[:most-1]) + "…"
}
