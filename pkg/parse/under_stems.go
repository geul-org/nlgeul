//ff:func feature=parse type=reader control=sequence
//ff:what underStems — with a word table, the tail that ends at j with the particle 는 or 를 put under the last syllable of the stem as the final consonant ㄴ or ㄹ (아버질 = 아버지+(를), 얘긴 = 얘기+(는)): the stem is read with that syllable as it was before the consonant (base), the particle is written out under its own name (underStemNames), and the word before it must pass the graph underStemGate (a nominal of the word table, whose letters as they are written are no word of the tables and no predicate's stem of the table with the consonant as its closing); the piece's verdict is that of the graph of addUnder, which rebuts it as a form no table lists; nothing where the syllable has neither consonant, nor where a Hangul letter is written right after it (the graph of addUnder)
package parse

import (
	"unicode/utf8"

	"github.com/geul-org/nlgeul/pkg/rule"
)

func (sc *scan) underStems(j int) []tail {
	if sc.ix.under == nil || j < 1 {
		return nil
	}
	jong := rule.JongOf(sc.s[j-1])
	name, ok := underStemNames[jong]
	if !ok {
		return nil
	}
	key, _ := utf8.DecodeLastRuneInString(name)
	v := sc.judge(sc.ix.under, j, j, rule.Piece{Form: string(key), HasStem: true, Right: sc.right(j), Next: -1})
	if v <= 0 {
		return nil
	}
	e := sc.ix.named(key, name)
	pc := piece{"(" + string(key) + ")", name, v, sc.ix.pref(e.count, string(key)), tailOf(e), false, ""}
	return []tail{{start: j, pieces: []piece{pc}, base: sc.s[j-1] - rune(jong), gate: sc.ix.underGate}}
}
