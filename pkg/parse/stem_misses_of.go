//ff:func feature=parse type=reader control=iteration dimension=1
//ff:what stemMissesOf — the lines of the misses table that are stems put in as candidates, in their order, each as its written form, right form and kind
package parse

func stemMissesOf(lines []missLine) []stemMiss {
	var out []stemMiss
	for _, m := range lines {
		if m.stem {
			out = append(out, stemMiss{m.wrong, m.right, m.kind})
		}
	}
	return out
}
