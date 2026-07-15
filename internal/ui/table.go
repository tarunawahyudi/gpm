package ui

import (
	"fmt"
	"io"
	"strings"
)

// PrintTable renders a simple aligned table. Cell (row, col) is bolded if
// boldRow(row) returns true for that row index (used to highlight the
// active profile).
func PrintTable(w io.Writer, headers []string, rows [][]string, boldRow func(row int) bool) {
	widths := make([]int, len(headers))
	for i, h := range headers {
		widths[i] = len([]rune(h))
	}
	for _, row := range rows {
		for i, cell := range row {
			if i < len(widths) && len([]rune(cell)) > widths[i] {
				widths[i] = len([]rune(cell))
			}
		}
	}

	var headerLine strings.Builder
	for i, h := range headers {
		headerLine.WriteString(padRight(h, widths[i]))
		if i != len(headers)-1 {
			headerLine.WriteString("  ")
		}
	}
	_, _ = fmt.Fprintln(w, Header(headerLine.String()))

	for ri, row := range rows {
		var line strings.Builder
		for i, cell := range row {
			if i < len(widths) {
				line.WriteString(padRight(cell, widths[i]))
			} else {
				line.WriteString(cell)
			}
			if i != len(row)-1 {
				line.WriteString("  ")
			}
		}
		text := line.String()
		if boldRow != nil && boldRow(ri) {
			text = Active(text)
		}
		_, _ = fmt.Fprintln(w, text)
	}
}

func padRight(s string, n int) string {
	l := len([]rune(s))
	if l >= n {
		return s
	}
	return s + strings.Repeat(" ", n-l)
}
