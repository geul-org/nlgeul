//ff:func feature=parse type=helper control=iteration dimension=2
//ff:what plainBranch — a candidate as it is sent up: each part that plainPart tells is named 열쇠:관형사, in a copy of the candidate's words and their parts (the candidate itself is not changed); the candidate as it is, and false, when it has no such part
package parse

func plainBranch(br Branch) (Branch, bool) {
	changed := false
	words := make([]Eojeol, len(br.Words))
	for i, w := range br.Words {
		words[i] = w
		words[i].Parts = append([]Part{}, w.Parts...)
		for k, p := range words[i].Parts {
			if plainPart(p) {
				words[i].Parts[k].Name, changed = Name{keyKind, determinerLabel}, true
			}
		}
	}
	if !changed {
		return br, false
	}
	br.Words = words
	return br, true
}
