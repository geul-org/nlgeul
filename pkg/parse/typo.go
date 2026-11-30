//ff:type feature=parse type=model
//ff:what typo — what a stem written wrong stands for (a line of the misses table): the right form of the word (a key of the word table or a closed-set word) and the kinds the lines give
package parse

type typo struct {
	right string
	kinds int
}
