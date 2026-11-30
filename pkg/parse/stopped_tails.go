//ff:func feature=parse type=reader control=iteration dimension=1
//ff:what stoppedTails — the tails that end with a mark that closes the words before it (stopAt), each told stopped: every tail that ends where the mark begins, and no tail (a word of no markers), closed by each candidate of the mark; the readers that ask how letters read see them, but no word grows with them (extend), as the mark is a word of its own (stopWords)
package parse

func stoppedTails(lefts []tail, stops []piece, start int) []tail {
	var out []tail
	for _, stop := range stops {
		out = append(out, joined(lefts, stop)...)
		out = append(out, tail{start: start, pieces: []piece{stop}})
	}
	for i := range out {
		out[i].stopped = true
	}
	return out
}
