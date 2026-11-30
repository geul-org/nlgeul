//ff:func feature=parse type=helper control=iteration dimension=1
//ff:what drained — every stretch a unit's reader has left to give, in order (the unit is read to its end)
package parse

func drained(r *unitReader) []unitStretch {
	var out []unitStretch
	for st, ok := r.next(); ok; st, ok = r.next() {
		out = append(out, st)
	}
	return out
}
