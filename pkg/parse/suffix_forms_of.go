//ff:func feature=parse type=reader control=iteration dimension=1
//ff:what suffixFormsOf — the forms of the lines of the table of suffixes that bear a mark (a place, suffixLong, suffixNumber), in the order of the lines
package parse

func suffixFormsOf(rows []suffixRow, mark int) []string {
	var out []string
	for _, r := range rows {
		if r.marks&mark != 0 {
			out = append(out, r.entry.form)
		}
	}
	return out
}
