//ff:func feature=parse type=helper control=sequence
//ff:what frameName — the name of the head of a pair's unit read as its letter alone: none for most signs of a pair (' <), and for a sign the table of pairs reads only at the two ends of a word (barEnds: │) the first name the tables of special letters give it, the kind it is named with at any other place (│[:기호:상자 그림])
package parse

func frameName(sign rune) Name {
	names := formNames(sign)
	if pairRows[sign].bars&barEnds == 0 || len(names) == 0 {
		return Name{}
	}
	return nameOf(names[0])
}
