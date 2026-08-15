package output

import (
	"fmt"
	"io"
	"strings"
)

// Plain writes rows as tab-separated values (no header, no colors).
func Plain(w io.Writer, rows [][]string) {
	for _, row := range rows {
		fmt.Fprintln(w, strings.Join(row, "\t"))
	}
}
