//ff:func feature=parse type=reader control=iteration dimension=1
//ff:what units — the pieces after a number that end at j: a greater number, 여, a unit of the table, 째, in that order, the first of them right after a number (a run of digits or a number of one letter, numberLetter: ①; for all but a greater number also Hangul numerals or a Latin letter of the table, and before 목 a letter of orderLetters; before a unit of sinoUnits, 인, only Sino-Korean ones: sinoNumerals); a suffix of bareSuffixes is read after a unit with no number before it too (bareUnits); a piece is told that it numbers a part of a provision when its number begins with 제 or a joint to a following number stands right after it (jointAt: 31조의4); a piece right after the digits that end a run of Latin letters and digits cut before them (digitCut) is told that the number and it are a word when that run is a word of the word table (cutWord: the word stands first); a unit is read after an approximate number written in Hangul too, the second number a piece before the unit (approxTails: 칠팔년); and letters no table lists that are guessed to be a unit by their shape (guessTails: BU of 1688BU)
package parse

import (
	"unicode"

	"github.com/geul-org/nlgeul/pkg/rule"
)

// next is the place of the piece to the right (0 for none). open tells
// that nothing is known to follow at j, so that letters running on are
// looked for. A piece next to a run that is no number is judged too,
// so that the trace tells why it is no unit. With a word table, after a run of digits a
// unit ends its word even when letters run on: another word begins
// there (10개 언어). After a Hangul numeral or a Latin letter it does
// not (사회적 is no 사+회). A digit running on does not hold the unit
// back with no word table either (5'10").
func (sc *scan) units(j, next int, open bool) []tail {
	var out []tail
	for _, e := range sc.ix.after[sc.at(j-1)] {
		start := j - len([]rune(e.form))
		if start < 1 || string(sc.s[start:j]) != e.form || !placed(e.slot, next) {
			continue
		}
		lefts, words := sc.units(start, e.slot, false), sinoNumerals(e.form, sc.numerals(start))
		if e.slot == placeBig {
			words = nil
		}
		if e.form == letterUnit {
			words = withOrderLetter(words, sc.orderLetter(start))
		}
		if len(lefts) == 0 && len(words) == 0 && !rule.RunRune(sc.s[start-1]) && !numberLetter(sc.s[start-1]) {
			out = append(out, sc.bareUnits(e, start, j)...)
			continue
		}
		facts := rule.Piece{Form: e.form, HasStem: true, Next: -1, Right: rule.RightDone, Num: sc.numEnds[start] || len(lefts)+len(words) > 0, Order: sc.ordEnds[start] || sc.jointAt(j), Whole: sc.cutWord(start)}
		runs := open && sideOf(string(sc.at(j))) != 0
		if runs && !sc.ix.lexed && !unicode.IsDigit(sc.at(j)) {
			facts.Right = rule.RightOther
		}
		v := sc.judge(e, start, j, facts)
		if v <= 0 {
			continue
		}
		pc := piece{e.form, e.name, v, sc.ix.afterPrefs[e.slot == placeBig], rule.TailAux, false, ""}
		if sc.numEnds[start] {
			out = append(out, tail{start: start, pieces: []piece{pc}})
		}
		if runs && !unicode.IsDigit(sc.at(j)) {
			facts.Right = rule.RightOther
		}
		out = append(out, sc.numeralTails(e, start, j, facts, pc, words)...)
		if e.slot != placeBig {
			out = append(out, sc.approxTails(e, start, j, facts, pc)...)
		}
		out = append(out, joined(sc.digitLefts(lefts, facts.Right), pc)...)
	}
	return append(out, sc.guessTails(j, next, open)...)
}
