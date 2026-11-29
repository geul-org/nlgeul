//ff:func feature=parse type=helper control=sequence
//ff:what cutAt — do the letters from b to j stand right before the digits of a run of Latin letters and digits that was cut there (digitCut: box of box12 before 개): the cut shows the boundary, as a change of script does, so that letters no table lists stand there as a word of their own
package parse

func (sc *scan) cutAt(b, j int) bool {
	a, ok := sc.atoms[b]
	return ok && a.end == j && !a.num && sc.wide[b] > j
}
