package output

import (
	"fmt"
	"io"
	"strings"
	"text/tabwriter"
)

// Table writes rows as an aligned table to w.
// The first row is treated as the header.
func Table(w io.Writer, rows [][]string) {
	tw := tabwriter.NewWriter(w, 0, 4, 3, ' ', 0)
	for i, row := range rows {
		line := strings.Join(row, "\t")
		if i == 0 {
			// Header in uppercase.
			line = strings.ToUpper(line)
		}
		fmt.Fprintln(tw, line)
	}
	tw.Flush()
}
