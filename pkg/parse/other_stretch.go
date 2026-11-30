//ff:type feature=parse type=model
//ff:what otherStretch — one stretch of the other reading of a span of code (its letters read as words between two backticks that open and close): the stretch, where it begins in the letters of the span's unit (the spaces inside the span counted), and whether no space stands right before it
package parse

type otherStretch struct {
	st    unitStretch
	at    int
	glued bool
}
