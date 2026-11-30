//ff:func feature=parse type=helper control=iteration dimension=1
//ff:what keepGate — tails with the graph the word before them must pass, for those that have none yet: a graph a piece nearer the stem set (a suffix's: 비+율 before the suffix 이 of a name) stays
package parse

func keepGate(tails []tail, gate *entry) []tail {
	for i := range tails {
		if tails[i].gate == nil {
			tails[i].gate = gate
		}
	}
	return tails
}
