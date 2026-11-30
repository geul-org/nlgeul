//ff:type feature=parse type=model
//ff:what unitStretch — one stretch of a unit as the stream takes it: its contest (the letters, and the branches when it is read the old way: the signs at the unit's edges, and a unit with a sign of a pair written onto) and, when the net read it, its cells, from which the region is made, for one that a window cut off, how to read it again (redo), and, for a span of code, the stretches the same letters make read as words between two backticks that open and close (others) and whether the span leans to that reading (leans)
package parse

type unitStretch struct {
	contest Contest
	cells   *cells
	redo    *redo
	others  []otherStretch
	leans   bool
}
