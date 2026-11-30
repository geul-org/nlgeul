//ff:func feature=parse type=reader control=iteration dimension=2
//ff:what closingByName — the entry of the closing tables with the name given, the first of them in the order addClosings puts them in (the right closing a closing written wrong is copied from); nil when the tables have none
package parse

func closingByName(name string) *entry {
	for _, m := range ClosingMarkers() {
		for _, e := range closingEntries(m) {
			if e.name == name {
				return e
			}
		}
	}
	return nil
}
