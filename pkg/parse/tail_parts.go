//ff:func feature=parse type=helper control=sequence
//ff:what tailParts — the parts of a word after its stem, which stands first or right after the prefixes at the word's head (all of them when it has no stem)
package parse

func tailParts(e Eojeol) []Part {
	if i := prefixLen(e.Parts); i < len(e.Parts) && e.Parts[i].Stem {
		return e.Parts[i+1:]
	}
	return e.Parts
}
