//ff:func feature=parse type=reader control=iteration dimension=1
//ff:what loadSigns — the names of the signs read from their table: a sign and one of its candidates a line (its kind and what it is in that kind, joined with a colon: 기호:쉼표; the kind alone when the table leaves the second out, noForm: 제목), the candidates of a sign in the order of their lines
package parse

import "github.com/geul-org/nlgeul/pkg/data"

func loadSigns(rows []data.Row) (map[rune][]string, error) {
	out := map[rune][]string{}
	for _, row := range rows {
		sign, err := row.Rune(0)
		if err != nil {
			return nil, err
		}
		name := row.Cells[1]
		if row.Cells[2] != noForm {
			name += ":" + row.Cells[2]
		}
		out[sign] = append(out[sign], name)
	}
	return out, nil
}
