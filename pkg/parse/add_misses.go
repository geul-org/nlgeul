//ff:func feature=parse type=rule control=iteration dimension=1
//ff:what addMisses — put the stems the misses table gives as written wrong (ix.stemMisses) among the misspelt forms, by the written form, with the right form and the kind the line names; lines with the same two forms join their kinds, other right forms follow in the order of the table
package parse

// It is read when the word table is loaded, so that a stem written
// wrong is judged by the right form's lines of the word table (and its
// closed sets): the name it prints is the right form's.
func (ix *index) addMisses() {
	for _, m := range ix.stemMisses {
		ix.typos[m.wrong] = typoJoined(ix.typos[m.wrong], m.right, m.kind)
	}
}
