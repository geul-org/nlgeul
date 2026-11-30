//ff:func feature=parse type=reader control=sequence
//ff:what unitScan — the scan of one unit before it is read: the letters that are read (coreOf), the unit's head, whether a sign that ends a sentence stands right after those letters in the unit (closes), whether a comma or an exclamation mark does (calls), whether the unit stands alone in a round bracket written right onto a word (bracketed), and whether those letters are the sound of Han characters glossed in a round bracket right after them (glossedBy), and whether the unit is the first of its sentence (first)
package parse

func unitScan(ix *index, u unit) *scan {
	sc := &scan{ix: ix, s: coreOf(u), head: u.head, headName: u.name, first: u.first}
	after := sc.signsAfter(u.text)
	sc.closed, sc.glossed = closes(after), glossedBy(sc.s[sc.head:], u.gloss, after)
	sc.called = calls(after)
	sc.bracketed = u.bracketed && after == ""
	return sc
}
