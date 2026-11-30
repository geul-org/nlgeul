//ff:func feature=parse type=helper control=iteration dimension=1
//ff:what writtenForms — the words given and the forms the misses table writes them wrong in (a stem written wrong whose right form is one of the words): the forms a stem of those words may be written in, in order, each once
package parse

import "slices"

func writtenForms(words []string, misses []stemMiss) []string {
	out := slices.Clone(words)
	for _, m := range misses {
		if slices.Contains(words, m.right) && !slices.Contains(out, m.wrong) {
			out = append(out, m.wrong)
		}
	}
	slices.Sort(out)
	return out
}
