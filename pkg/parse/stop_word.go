//ff:func feature=parse type=helper control=sequence
//ff:what stopWord — a mark that closes the words before it (stopAt) as a word of its own that ends at j: one part that is no stem, named as the mark is (.[:기호:마침표], ,[:기호:쉼표], …[:기호:줄임표]), with the mark's verdict and preference (none: the tables give it no count)
package parse

func stopWord(stop piece, j int) step {
	hidden, shown := hiddenOf(stop.text)
	e := step{end: j, word: Eojeol{Parts: []Part{{Text: shown, Hidden: hidden, Name: partName(stop.names, shown), Unseen: stop.unseen, Written: stop.wrote}}, End: j}, verdict: stop.verdict, pref: stop.pref}
	e.sig = e.word.String()
	return e
}
