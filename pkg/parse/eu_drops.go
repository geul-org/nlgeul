//ff:func feature=parse type=reader control=iteration dimension=1
//ff:what euDrops — the tails of the linking closing 어/아 fused into a stem's last ㅡ, which drops (따라 = 따르+아, 치러 = 치르+어), read inside a unit where the fused 어/아 of a vowel that does not change is not (place: nothing follows it in the tail, the unit does not end there and no auxiliary verb's stem stands right after): with a word table only, by each closing that is the fused 어/아 alone, and only as the stem with its ㅡ put back, not as the syllable as it stands (따라나왔다 is 따르+아 나오+았+다, and no 가+아 is read in 가나)
package parse

import (
	"slices"

	"github.com/geul-org/nlgeul/pkg/rule"
)

// A fused 어/아 that does not show (가, 서) is not read inside a unit
// because nothing would show the boundary there. A dropped ㅡ shows it:
// the letters are not the stem's (따라 is not 따르), and the stem asked
// for is a predicate's of the word table (asksStem) that the table does
// not give as 르 or 러 irregular and whose vowel the 어/아 fits
// (restored).
func (sc *scan) euDrops(j int, more bool) []tail {
	r := sc.s[j-1]
	if !sc.ix.lexed || more || j >= len(sc.s) || !rule.FusedVowel(r, true) || rule.FusedVowel(r, false) || sc.auxNext(j) {
		return nil
	}
	var out []tail
	for _, e := range sc.entriesAt(j) {
		if e.class != classClosing || e.lead != rule.LeadVowel || e.form != "" {
			continue
		}
		v := sc.judge(e, j, j, rule.Piece{HasStem: true, Slot: e.slot, Next: -1})
		if v <= 0 {
			continue
		}
		tails := sc.closingTails(sc.entryPiece(e, "", v), e, j)
		out = append(out, slices.DeleteFunc(tails, func(t tail) bool { return t.base == r })...)
	}
	return out
}
