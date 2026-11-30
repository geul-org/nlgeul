//ff:func feature=parse type=helper control=sequence
//ff:what stemPart — the stem of a word (its first part when that is a stem, or the part right after the prefixes at its head: prefixLen); the empty part when the word has no stem (a word of markers alone)
package parse

func stemPart(e Eojeol) Part {
	i := prefixLen(e.Parts)
	if i >= len(e.Parts) || !e.Parts[i].Stem {
		return Part{}
	}
	return e.Parts[i]
}
