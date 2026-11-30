//ff:func feature=parse type=reader control=iteration dimension=1
//ff:what closingMisses — the lines of the misses table that are closings put in as candidates, in their order, each as the written form (its syllables and lead) and the right closing's name
package parse

func closingMisses(lines []missLine) []typoClosing {
	var out []typoClosing
	for _, m := range lines {
		if m.closing {
			out = append(out, typoClosing{m.form, m.lead, m.name})
		}
	}
	return out
}
