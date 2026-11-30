//ff:type feature=parse type=model
//ff:what region — a stretch of a sentence and the ways of cutting it into words, kept while a stream hands the ways out one at a time: its span, its nodes (a word for each span any way puts one at), the best lambda of each node and the most a way can reach from it, the nodes that follow each, the ways of cutting there are (whether a line of spans is one of them: member, and how many there are: ways, a big number), the walks not yet taken further, the segments made so far and how many of them were sent, the ways the search made by joining nodes that no cut has (skipped), the places where a word printed the same came with other values (clashes), and for a region a window cut off and the stream has sent, how to read it again (redo: then it holds no nodes, only its span and how many ways were sent), what the rules of a sentence added to its candidates' preferences (lifts), the trace lines to give when it is sent (notes), whether the rules of a sentence have judged it (judged), and, for a region of two readings that leans to one (joinRegions), the nodes that begin the other, whose walks are kept back until the first way is made (late), and whether they have been put in (freed)
package parse

import "math/big"

type region struct {
	span    Span
	nodes   []Node
	best    []float64
	rest    []float64
	next    [][]int
	member  func([]Span) bool
	ways    *big.Int
	front   frontier
	out     []Segment
	sent    int
	skipped int
	clashes int
	redo    *redo
	lifts   []lift
	notes   []string
	judged  bool
	late    []int
	freed   bool
}
