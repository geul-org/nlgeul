//ff:func feature=parse type=helper control=sequence
//ff:what sideNumberName — what a number of a fraction is called, as the number is called where it stands alone: with a sign at its front as headShown names that sign (-1[:부호:음], $1[:돈:달러]), with the prefix 제 as orderNumName (제1[ko:차례:십진]), else by its letters (numberNameOf: 3[:수:십진], 1,000[:수:십진], 1.5[:수:십진])
package parse

func sideNumberName(text string) Name {
	head := numberHead(text)
	if head == string(orderHead) {
		return nameOf(orderNumName)
	}
	if head != "" {
		return nameOf(headShown[headSigns[[]rune(head)[0]]])
	}
	return nameOf(numberNameOf(text))
}
