//ff:func feature=parse type=helper control=iteration dimension=2
//ff:what plainBranch — a candidate as it is sent up: each part that has a name of its own to be sent up under is named so (plainName: 한[관형사:한] as 한[ko:열쇠:관형사], an address, a path and a file's name as 열:URI), in a copy of the candidate's words and their parts (the candidate itself is not changed); the candidate as it is, and false, when it has no such part
package parse

func plainBranch(br Branch) (Branch, bool) {
	changed := false
	words := make([]Eojeol, len(br.Words))
	for i, w := range br.Words {
		words[i] = w
		words[i].Parts = append([]Part{}, w.Parts...)
		for k, p := range words[i].Parts {
			if name, ok := plainName(p); ok {
				words[i].Parts[k].Name, changed = name, true
			}
		}
	}
	if !changed {
		return br, false
	}
	br.Words = words
	return br, true
}
