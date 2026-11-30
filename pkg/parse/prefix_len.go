//ff:func feature=parse type=helper control=iteration dimension=1
//ff:what prefixLen — how many parts at the head of a word are prefixes (named 접두:<form>); the stem, when the word has one, is the part right after them
package parse

func prefixLen(parts []Part) int {
	n := 0
	for n < len(parts) && !parts[n].Stem && parts[n].Name.Kind == prefixKind {
		n++
	}
	return n
}
