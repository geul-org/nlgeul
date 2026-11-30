//ff:type feature=parse type=model
//ff:what prefix — one line of the table of prefixes: the letters of a prefix written onto the head of a word, what it takes after it (a word of the word table, prefixWord; a number, prefixNumber) and whether it takes a predicate's stem of one syllable (short)
package parse

type prefix struct {
	form  string
	takes int
	short bool
}
