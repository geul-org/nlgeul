//ff:func feature=parse type=reader control=sequence
//ff:what missRowOf — one row of the misses table held in the program, read by missLineOf; an error names the row
package parse

import "github.com/geul-org/nlgeul/pkg/data"

func missRowOf(row data.Row) (missLine, error) {
	m, err := missLineOf(row.Cells[0], row.Cells[1])
	if err != nil {
		return missLine{}, row.Errf(1, "%v", err)
	}
	return m, nil
}
