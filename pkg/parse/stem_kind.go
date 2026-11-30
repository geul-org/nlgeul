//ff:func feature=parse type=helper control=sequence
//ff:what stemKind — the name of a stem as the rules of a sentence are told it (rule.Near.Kind): the name a table gives it, "" for a stem no table lists, named by a guess (guessStem) or not
package parse

func stemKind(p Part) string {
	if guessStem(p) {
		return ""
	}
	return p.Name.kindForm()
}
