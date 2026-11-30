//ff:func feature=parse type=reader control=iteration dimension=1
//ff:what loadMisses — read a misses table (a file of the tables' form: the first line names the columns 틀린 꼴 and 바른 해석, lines that begin with "# " and empty lines skipped), each line read by missRowOf, in the order of the file; none for an empty path; a file that cannot be read or a line this layer cannot read is an error
package parse

import (
	"fmt"

	"github.com/geul-org/nlgeul/pkg/data"
)

// The misses table holds the written forms this layer reads as written
// wrong, each with the reading it stands for, the right form marked with
// the form written (헤모글로빈[ko:열쇠:체언,오타정정:해모글로빈]). A
// written form may have more than one line, one for each reading. The
// table is kept apart from the word table and made outside this
// repository (data/misses.tsv); it is not a rule: a form written wrong
// in a way the table does not hold is not read so. The lines of one
// piece that is a stem (of the word table's kinds or of a closed set) or
// a closing of the tables are put in as candidates (stemMissesOf,
// closingMisses); the others are held and not put in (missLine.why).
func loadMisses(path string) ([]missLine, error) {
	if path == "" {
		return nil, nil
	}
	rows, err := data.FileRows(path, 2)
	if err != nil {
		return nil, fmt.Errorf("오표기 표: %w", err)
	}
	out := make([]missLine, 0, len(rows))
	for _, row := range rows {
		m, err := missRowOf(row)
		if err != nil {
			return nil, fmt.Errorf("오표기 표: %w", err)
		}
		out = append(out, m)
	}
	return out, nil
}
