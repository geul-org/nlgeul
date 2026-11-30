//ff:func feature=parse type=helper control=iteration dimension=1
//ff:what plainBranches — the candidates of a node as they are sent up: each with its plain names (plainBranch), in their order, and a candidate that prints the same as one before it left out (the word table's own candidate of the same letters, which stood right behind with the same values; the same letters read as a path and as a file's name, both sent up as 열:URI: the first of them stays); the candidates as they are when none has a part to rename
package parse

func plainBranches(bs []Branch) []Branch {
	var out []Branch
	seen := map[string]bool{}
	any := false
	for _, b := range bs {
		p, changed := plainBranch(b)
		any = any || changed
		if s := p.String(); !seen[s] {
			seen[s] = true
			out = append(out, p)
		}
	}
	if !any {
		return bs
	}
	return out
}
