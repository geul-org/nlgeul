//ff:func feature=parse type=reader control=iteration dimension=1
//ff:what underParticles — with a word table, the tails that end at j with the particle 를 put under the last syllable of an adverbial particle as the final consonant ㄹ (학교엘 = 학교+에+(를), 친구에겔 = 친구+에게+(를), 한텔 = 한테+(를)): each particle chain that ends at j once the consonant is taken away and whose last piece is an adverbial case particle (부사격) with letters of its own before j, with (를) under its own name as one more piece; the piece's verdict is that of the graph of addUnder (a form no table lists, and the particle ends its word); nothing where the syllable's final consonant is not ㄹ
package parse

import (
	"slices"
	"strings"

	"github.com/geul-org/nlgeul/pkg/rule"
)

// 를 is put after an adverbial particle (학교에를 가다: the dictionary's
// 를 after an adverbial word, for emphasis), and shortened onto it as
// onto a nominal (underStems). The tails are read by a scan of its own
// whose letter before j has no final consonant.
func (sc *scan) underParticles(j int) []tail {
	if sc.ix.under == nil || j < 2 || rule.JongOf(sc.s[j-1]) != rule.JongL {
		return nil
	}
	name := underStemNames[rule.JongL]
	v := sc.judge(sc.ix.under, j, j, rule.Piece{Form: "를", HasStem: true, Right: sc.right(j), Next: -1})
	if v <= 0 {
		return nil
	}
	sub := *sc
	sub.s = slices.Clone(sc.s)
	sub.s[j-1] -= rune(rule.JongL)
	sub.placeLetters()
	e := sc.ix.named('를', name)
	var out []tail
	for _, t := range sub.chains(j, 0, -1) {
		if t.start >= j || !strings.HasPrefix(t.pieces[len(t.pieces)-1].names, "부사격:") {
			continue
		}
		out = append(out, joined([]tail{t}, piece{"(를)", name, v, sc.ix.pref(e.count, "를"), tailOf(e), false, ""})...)
	}
	return out
}
