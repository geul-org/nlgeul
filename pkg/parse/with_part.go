//ff:func feature=parse type=helper control=sequence
//ff:what withPart — a copy of a candidate whose word k has the part given in place of its first part, the parts after it kept (the marks that close a sign read as a word of its own: ?+…); the candidate itself is not changed
package parse

func withPart(br Branch, k int, p Part) Branch {
	out := br
	out.Words = append([]Eojeol{}, br.Words...)
	out.Words[k].Parts = append([]Part{p}, br.Words[k].Parts[1:]...)
	return out
}
