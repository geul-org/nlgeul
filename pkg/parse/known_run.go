//ff:func feature=parse type=reader control=iteration dimension=1
//ff:what knownRun — the reading of a stem the tables list as the run of Latin letters and digits it is written with (runName), when the stem from b to end is exactly one run that no sign joins into a name: a word of the table that is such a run is read as the run as well, behind the table's readings given (AI[ko:열쇠:체언] and AI[:열:영숫자], the[ko:열쇠:관형사] and the[:열:영숫자]), with the run's verdict or the best verdict of the table's readings when that is lower (P of P형: a word of one letter is lowered, and the run does not come before it); none for a stem of other letters or an atom with a name of its own (a number, a path, a file name)
package parse

// The word table lists words of another script as it lists the words
// of Hangul (AI, value, the, on), and such a word is still a run of
// Latin letters and digits: a name, a code, a word of a title quoted in
// its own language. The table's reading comes first and the run's
// reading is a candidate behind it, with the verdict a run no table
// lists has, so that what follows the run is read as it is after such
// a run (AI[:열:영숫자]+(이)[ko:서술격:이(빠짐)]+다). A word of the table is
// the reading to begin with, so the run's verdict is never above the
// best of the table's readings of the same letters.
func (sc *scan) knownRun(b, end int, known []stemCandidate) []kindCandidate {
	marks := sc.atomStem(b, end)
	if len(marks) != 1 || marks[0].name != runName {
		return nil
	}
	top := 0.0
	for _, c := range known {
		top = max(top, c.v)
	}
	return []kindCandidate{{0, runName, min(marks[0].v, top)}}
}
