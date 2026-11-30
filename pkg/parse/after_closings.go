//ff:func feature=parse type=reader control=iteration dimension=1
//ff:what afterClosings — the tails that end with a particle right after a closing: an auxiliary particle after a linking closing (보+지+도, 먹+고+는), not after another particle, with a word table any particle after a naming closing, 기 or 음 or ㅁ (있+기+는, 받+기+에+는, 있+음+을, 하+였+음+으로써), also when the stem and ㅁ are one syllable right before the particle (되+(ㅁ)+을, 하+(ㅁ)+을), and a particle after a closing that asks, inside a chain too (맞+는지+를, 가+(ㄹ)지+도), and a particle after one of the few closings it is written onto (끄+지+를, pickedClosings); each predicate tail that ends before the particle with such a closing, judged by the graph of the pair, with the particle as one more piece; and a particle of closingParticles after a closing of its row, under that name only (먹+겠+다+야); a particle read only right after a closing (ended: the 야 after a consonant) is read by its name alone, as one of the auxiliary particles after a linking closing (가+(ㄴ)다면+야) or by its row; not for a pair that is a closing of the tables itself (어도, 지만), but for a case particle of closingParticles after a final closing it is read beside that closing (가+겠+다+가 beside 가+겠+다가: a sentence quoted as a nominal takes a case particle, the user's decision of 2026-11-30); a particle of closingParticles is not read where letters of the stem, the closing and the particle together are a word of the word table (살아나 is that word, not 살+아+나); a case particle of closingParticles, written onto the final closing of a sentence quoted as it stands (가+(ㄴ)다+를), is not read after a tail whose copula stem is dropped: the letters are those of a nominal and a particle (바다+를); the tails before a particle after 기 are looked up as chained, so that a copula stem dropped before 기 is read there and nowhere else (문제+(이)+기+도)
package parse

import (
	"strings"

	"github.com/geul-org/nlgeul/pkg/rule"
)

func (sc *scan) afterClosings(start, depth int, pc piece, e *entry) []tail {
	name := auxName(e)
	noun := !e.ended && sc.ix.nounAux != nil && start >= 1 && namingEnd(sc.s[start-1])
	ask := !e.ended && start >= 2 && lastOfAny(askClosings, sc.s[start-1])
	link := start >= 2 && name != "" && depth == 0
	picked := !e.ended && start >= 2 && sc.ix.pickedAux[pc.text] != nil && lastOfAny(pickedClosings[pc.text], sc.s[start-1])
	named := start >= 2 && endsNamed(sc.ix.namedEnds[e.name], sc.s[start-1])
	if !noun && !ask && !link && !picked && !named {
		return nil
	}
	aux, end := pc, start+len([]rune(pc.text))
	aux.names = name
	var out []tail
	for _, t := range sc.closings(start, false, noun) {
		last := t.pieces[len(t.pieces)-1]
		pair := strings.ReplaceAll(strings.ReplaceAll(last.text, "(", ""), ")", "") + pc.text
		at := rule.Piece{Form: pc.text, Before: last.names, HasStem: true, Next: -1}
		switch {
		case sc.ix.closingSet[pair] && !(named && e.kase != 0):
		case named && e.kase != 0 && droppedIn(t):
		case named && sc.wordOver(t.start, end):
		case noun && sc.judge(sc.ix.nounAux, start, end, at) > 0:
			out = append(out, joined([]tail{t}, pc)...)
		case ask && sc.judge(sc.ix.askAux, start, end, at) > 0:
			out = append(out, joined([]tail{t}, pc)...)
		case link && sc.judge(sc.ix.linkAux, start, end, at) > 0:
			out = append(out, joined([]tail{t}, aux)...)
		case picked && sc.judge(sc.ix.pickedAux[pc.text], start, end, at) > 0:
			out = append(out, joined([]tail{t}, pc)...)
		case named && sc.judge(sc.ix.namedAux[e.name], start, end, at) > 0:
			out = append(out, joined([]tail{t}, pc)...)
		}
	}
	return out
}
