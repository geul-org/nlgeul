//ff:func feature=parse type=reader control=sequence
//ff:what guessTails — the letters that end at j read as a unit guessed by their shape alone (BU of 1688BU: guessCut), where a unit of the table would stand after the number (placed) and a number ends right before them: one piece named guessUnitName, judged by the guess's graph with the facts a unit of the table is judged by and with a unit's preference; none where no guessed letters end at j
package parse

import (
	"unicode"

	"github.com/geul-org/nlgeul/pkg/rule"
)

// The letters are told to run on as a unit of the table is (units):
// with no word table, letters right after them that are no digit hold
// the guess back.
func (sc *scan) guessTails(j, next int, open bool) []tail {
	start, ok := sc.guess[j]
	if !ok || !placed(placeUnit, next) || !sc.numEnds[start] {
		return nil
	}
	e := sc.ix.guess
	facts := rule.Piece{Form: string(sc.s[start:j]), HasStem: true, Next: -1, Right: rule.RightDone, Num: true}
	if open && sideOf(string(sc.at(j))) != 0 && !sc.ix.lexed && !unicode.IsDigit(sc.at(j)) {
		facts.Right = rule.RightOther
	}
	v := sc.judge(e, start, j, facts)
	if v <= 0 {
		return nil
	}
	return []tail{{start: start, pieces: []piece{{facts.Form, e.name, v, sc.ix.afterPrefs[false], rule.TailAux, false, ""}}}}
}
