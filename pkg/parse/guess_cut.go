//ff:func feature=parse type=reader control=sequence
//ff:what guessCut — where the k-th run is cut in two before letters that are guessed to be a unit by their shape alone (1688BU: 1688 and BU), or 0 and false: the run is digits and then Latin letters to its end, no more letters than guessLimit; the letters are no unit of the unit table and no word of the word table, and the run as a whole is no word of the word table and no hexadecimal number (0xFF); no sign ties the run to the run after it (12a-3 stays one name), and the runs before it let it be cut (guessJoined: 1,688BU is a number and the letters; F-35BU stays one name)
package parse

import (
	"slices"
	"strings"
)

// The shape is the narrow one a unit of the table written in Latin
// letters has right after a run of digits (unitCut). A word of the
// tables is read by the tables: the guess stands only where they are
// silent.
func (sc *scan) guessCut(runs [][2]int, k int) (int, bool) {
	r := runs[k]
	run := string(sc.s[r[0]:r[1]])
	letters := strings.TrimLeft(run, "0123456789")
	n := len([]rune(letters))
	cut := r[1] - n
	if cut == r[0] || n == 0 || n > guessLimit || strings.ContainsFunc(letters, func(c rune) bool { return !isLatinLetter(c) }) {
		return 0, false
	}
	_, word := sc.ix.lex[letters]
	_, whole := sc.ix.lex[run]
	if word || whole || hexRun(run) || slices.Contains(unitWords, letters) {
		return 0, false
	}
	if k+1 < len(runs) && runs[k+1][0] == r[1]+1 && ties(sc.s, r, runs[k+1]) {
		return 0, false
	}
	if !sc.guessJoined(runs, k) {
		return 0, false
	}
	return cut, true
}
