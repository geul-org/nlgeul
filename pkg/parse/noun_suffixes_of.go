//ff:func feature=parse type=reader control=iteration dimension=1
//ff:what nounSuffixesOf — the suffixes read after a nominal among the lines of the table of suffixes, as particles, in the order of the lines
package parse

func nounSuffixesOf(rows []suffixRow) []entry {
	var out []entry
	for _, r := range rows {
		if r.marks&suffixNoun != 0 {
			out = append(out, r.entry)
		}
	}
	return out
}
