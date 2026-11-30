//ff:func feature=parse type=reader control=sequence
//ff:what prefixStep — the word a prefix makes with the word read right after it (e, from m): the prefix as a part named 접두:<form> before the stem, when the graph of prefixes lets it stand there (told the kinds prefixKinds gives and whether the prefix and the stem together are a word of the word table); its verdict is the lesser of the word's and the graph's, its preference the word's as a word that begins where the prefix begins (the cost of its structure counted from b) and what the prefix's syllables cost as stem syllables; false when the graph does not let it stand
package parse

import (
	"math"

	"github.com/geul-org/nlgeul/pkg/rule"
)

func (sc *scan) prefixStep(p prefix, t tail, e step, b, m int) (step, bool) {
	stem := e.word.Parts[0]
	_, whole := sc.ix.lex[p.form+stem.Text]
	v := sc.judge(sc.ix.prefixGate, b, m, rule.Piece{Form: p.form, HasStem: true, Next: -1, Stem: sc.ix.prefixKinds(p, e), Whole: whole})
	if v <= 0 {
		return e, false
	}
	e.word.Parts = append([]Part{{Text: p.form, Name: Name{prefixKind, p.form}}}, e.word.Parts...)
	e.verdict = math.Min(e.verdict, v)
	e.pref += sc.ix.structure(m, t.pieces) - sc.ix.structure(b, t.pieces) + float64(m-b)*math.Log10(1.0/syllables)
	e.sig = e.word.String()
	return e, true
}
