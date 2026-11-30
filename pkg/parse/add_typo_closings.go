//ff:func feature=parse type=reader control=iteration dimension=1
//ff:what addTypoClosings — the entry of every closing the misses table gives as written wrong (ix.typoClosings), made from the entry of the right closing the row names (a row whose right closing the tables do not have makes none)
package parse

func (ix *index) addTypoClosings(rights map[string]*entry) {
	for _, row := range ix.typoClosings {
		if right := rights[row.Name]; right != nil {
			ix.addTypo(typoClosingEntry(right, row))
		}
	}
}
