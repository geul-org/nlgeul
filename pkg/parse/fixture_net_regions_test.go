//ff:func feature=parse type=helper control=iteration dimension=1
//ff:what netRegions — the regions a stream of the sentence queues when every unit has been read (by the net), in order; each unit is read one way (the other reading of a span of code or of two runs joined by a slash is left out: the old reading has none to match)
package parse

func netRegions(r *Reader, sentence string) []*region {
	st := r.Stream(sentence)
	for i := range st.units {
		st.units[i].others = nil
	}
	for st.read < len(st.units) {
		pullUnit(st)
	}
	return st.queue
}
