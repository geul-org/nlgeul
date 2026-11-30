//ff:func feature=parse type=reader control=iteration dimension=1
//ff:what TestAttachedClosing — a unit that is a predicate tail beginning with a closing (다, 고, 지만) or with the link vowel 으 before one (으니) is read as markers written apart from a stem: one word with no stem part, printed with a leading "+", with the verdict of the graph apartTailName, below a new word's and below a particle's written apart; a tail that begins with a slot (었다, 겠다) is not read so; end to end 으니 written apart keeps the new word of its letters before the attached reading
package parse

import (
	"strings"
	"testing"
)

func TestAttachedClosing(t *testing.T) {
	for in, want := range map[string]string{
		"다":  "+다[ko:맺음:다]",
		"고":  "+고[ko:맺음:고]",
		"지만": "+지만[ko:맺음:지만]",
		"으니": "+으[ko:이음:으]+니[ko:맺음:니]",
	} {
		sc := scanOf(in)
		got := sc.attached()
		if len(got) != 1 || got[0].sig != want || !got[0].last.word.Attach || got[0].verdict != sc.ix.apartTail || sc.ix.apartTail <= 0 || sc.ix.apartTail >= sc.ix.unknown {
			t.Errorf("%s: %v", in, got)
		}
	}
	for _, in := range []string{"었다", "겠다"} {
		if got := scanOf(in).attached(); len(got) != 0 {
			t.Errorf("%s: a tail that begins with a slot: %s", in, got[0].sig)
		}
	}
	sc := scanOf("로")
	if got := sc.attached(); len(got) != 1 || got[0].verdict != sc.ix.unknown {
		t.Fatal("a particle written apart keeps a new word's verdict", got)
	}
	r, _ := New(Options{Words: "testdata/words.tsv"})
	got := streamText(r, "되었 으니")
	if at, word := strings.Index(got, "+으[ko:이음:으]+니[ko:맺음:니]"), strings.Index(got, "\n으니[ko:추정:체언]\n"); at < 0 || word < 0 || word > at {
		t.Fatal("으니 written apart\n" + got)
	}
}
