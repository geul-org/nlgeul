//ff:func feature=parse type=reader control=iteration dimension=1
//ff:what fusedTails — the tails a piece fused into the stem's last syllable begins: one for each stem the syllable may come from, with the piece written in brackets as it was before fusing (a closing written wrong is the right closing, as it is printed); an 어/아 that leaves no trace in the letters, and a lone final consonant under a syllable other than the few it is always read under, ask with a word table for a predicate's stem of the table before them (asksStem); a piece taken out of a syllable written as it sounds (처 = 치+어: soundedRestores) stands no higher than the graph soundedName lets it
package parse

import (
	"math"

	"github.com/geul-org/nlgeul/pkg/rule"
)

func (sc *scan) fusedTails(pc piece, e *entry, start int) []tail {
	var out []tail
	for _, o := range sc.restoresAt(start, e.lead) {
		p := pc
		p.text = "(" + o.piece + ")" + e.form
		if e.wrote != "" {
			p.text = e.right
		}
		p.pref = sc.ix.fusedPref(e, o.piece, pc.pref)
		p.unseen = e.lead == rule.LeadVowel && e.form == "" && (!rule.FusedVowel(sc.s[start-1], false) || o.stem == sc.s[start-1])
		if rule.JungOf(o.stem) == jungI && rule.JungOf(sc.s[start-1]) == jungEo {
			p.verdict = math.Min(p.verdict, sc.ix.sounded)
		}
		t := tail{start: start, pieces: []piece{p}, base: o.stem, noYo: e.noYo, head: e.head}
		if sc.asksStem(e, start, o.stem) {
			t.gate = sc.ix.pred
		}
		out = append(out, t)
		if o.stem == '시' {
			out = append(out, sc.honors(p, start, e.form == "")...)
		}
	}
	return out
}
