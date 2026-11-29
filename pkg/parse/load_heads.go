//ff:func feature=parse type=reader control=iteration dimension=1
//ff:what loadHeads — the signs at the front of a number read from their table: a sign, its kind and what it is in that kind a line, the graph named with the kind and the sign (부호:-; headNames gives what it is printed as); a sign written on two lines is an error
package parse

import "github.com/geul-org/nlgeul/pkg/data"

func loadHeads(rows []data.Row) (map[rune]string, error) {
	out := map[rune]string{}
	for _, row := range rows {
		sign, err := row.Rune(0)
		if err != nil {
			return nil, err
		}
		if _, ok := out[sign]; ok {
			return nil, row.Errf(0, "앞 줄에 이미 적혀 있다")
		}
		out[sign] = row.Cells[1] + ":" + row.Cells[0]
	}
	return out, nil
}
