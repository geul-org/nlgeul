//ff:func feature=parse type=helper control=iteration dimension=1
//ff:what slashParts — the parts that print the candidates of a slash read as a word of its own, one for each candidate in order (midPart: /[:기호:빗금]); none for no candidate
package parse

func slashParts(marks []markCandidate) []Part {
	var out []Part
	for _, m := range marks {
		out = append(out, midPart("/", m.name, '/'))
	}
	return out
}
