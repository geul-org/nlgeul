//ff:func feature=parse type=reader control=sequence
//ff:what TestStepsOf — a word whose stem stands as two kinds is two candidates, each with its own kind, verdict and preference (the kind's count); in the first layer both stand whole; a closed-set word of two sets and an atom of two names are two candidates; a number read with nothing that tells it stands before the new word of its letters, and is left out where that new word does not stand of one verdict and preference; a word of one way is one candidate
package parse

import (
	"testing"

	"github.com/geul-org/nlgeul/pkg/rule"
)

func TestStepsOf(t *testing.T) {
	sc := wordsScan("지금", layerCost)
	sc.ix.lex["지금"] = word{kinds: kindNominal | kindAdverb, count: 100, by: [8]int{60, 0, 0, 40}}
	got := sc.stepsOf(0, 2, tail{start: 2})
	if len(got) != 2 || got[0].sig != "지금[ko:열쇠:체언]" || got[1].sig != "지금[ko:열쇠:부사]" || got[0].kind != kindNominal || got[1].kind != kindAdverb {
		t.Fatal(got)
	}
	if got[0].verdict == got[1].verdict || got[0].pref <= got[1].pref {
		t.Fatal("each kind has its own verdict and count", got[0].verdict, got[1].verdict, got[0].pref, got[1].pref)
	}
	if one := sc.wordOf(0, 2, tail{start: 2}); one.sig != got[0].sig {
		t.Fatal("wordOf is the first", one.sig)
	}
	first := wordsScan("작", layerKnown).stepsOf(0, 1, tail{start: 1})
	if len(first) != 2 || first[0].verdict != 1 || first[1].verdict != 1 || first[0].sig != "작[ko:열쇠:체언]" || first[1].sig != "작[ko:열쇠:형용사]" {
		t.Fatal(first)
	}
	two := scanOf("두").stepsOf(0, 1, tail{start: 1, pieces: []piece{{"다", "맺음:다", 1, -4, rule.TailPred, false, ""}}})
	if len(two) != 2 || two[0].sig != "두[ko:관형사:두]+다[ko:맺음:다]" || two[1].sig != "두[ko:보조 용언:두]+다[ko:맺음:다]" || two[0].verdict != two[1].verdict || two[0].pref != two[1].pref {
		t.Fatal("a word of two sets", two)
	}
	atom := scanOf("1/3").stepsOf(0, 3, tail{start: 3})
	if len(atom) != 2 || atom[0].sig == atom[1].sig || atom[0].verdict != atom[1].verdict || atom[0].pref != atom[1].pref {
		t.Fatal("an atom of two names", atom)
	}
	lone := wordsScan("사십", layerCost).stepsOf(0, 2, tail{start: 2})
	if len(lone) != 2 || lone[0].sig != "사십[ko:수:한글십진]" || lone[0].kind != 0 || lone[1].sig != "사십[ko:추정:체언]" || lone[0].verdict > lone[1].verdict {
		t.Fatal("a number behind the word table's words, of letters the table lacks, before their new word", lone)
	}
	glued := &scan{ix: streamReader(t, "words-sentence.tsv").ix, s: []rune("밥학생이되었다")}
	glued.prepare()
	if was := glued.stepsOf(3, 4, tail{start: 4}); len(was) != 2 || was[0].sig != "이[ko:관형사:이]" || was[1].sig != "이[ko:수:한글십진]" {
		t.Fatal(was)
	}
	glued.marks[4] = map[int]bool{3: true}
	if now := glued.stepsOf(3, 4, tail{start: 4}); len(now) != 1 || now[0].sig != "이[ko:관형사:이]" {
		t.Fatal("no number where the new word of its letters does not stand (the letters read as markers there)", now)
	}
	if one := scanOf("고양이").stepsOf(0, 3, tail{start: 3}); len(one) != 1 || one[0].word.Parts[0].Name != (Name{"추정", "체언"}) {
		t.Fatal("a new word is one candidate", one)
	}
}
