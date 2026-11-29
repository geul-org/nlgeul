//ff:func feature=parse type=reader control=iteration dimension=1
//ff:what headNames — what a number that begins with a sign of the table of number heads is called, by the name of the sign's graph (loadHeads): the line's kind and what it is in that kind, joined with a colon (부호:- is 부호:음, 돈:$ is 돈:달러)
package parse

import "github.com/geul-org/nlgeul/pkg/data"

func headNames(rows []data.Row) map[string]string {
	out := map[string]string{}
	for _, row := range rows {
		out[row.Cells[1]+":"+row.Cells[0]] = row.Cells[1] + ":" + row.Cells[2]
	}
	return out
}
