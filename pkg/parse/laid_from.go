//ff:func feature=parse type=helper control=iteration dimension=1
//ff:what laidFrom — the stretches of one unit of the other reading of a span of code, each with its place in the letters of the span's unit: the first at the place given, the next right after the letters of the one before; every stretch but the first is glued, the first when told; what a window kept to read a stretch again is dropped (the stretch is whole as it is)
package parse

func laidFrom(stretches []unitStretch, at int, glued bool) []otherStretch {
	out := make([]otherStretch, 0, len(stretches))
	for i, st := range stretches {
		st.redo = nil
		out = append(out, otherStretch{st: st, at: at, glued: glued || i > 0})
		at += len([]rune(st.contest.Text))
	}
	return out
}
