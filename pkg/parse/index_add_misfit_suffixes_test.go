//ff:func feature=parse type=reader control=iteration dimension=1
//ff:what TestAddMisfitSuffixes — with a word table the suffixes 률 and 율 have one more entry each, read where the other of the two is right (률 after ㄴ or a vowel, 율 after a consonant other than ㄴ) and lowered there to (1-forceMisfit)/(1+forceMisfit), not where its own form fits nor after what is no Hangul syllable, past the graph of a suffix; a suffix that attaches anywhere (당, 용) has none; end to end 출산률 and 보장율 are read so beside the right 보장률, and a whole word of the table (합격률) stands first with the suffix reading behind it
package parse

import (
	"math"
	"strings"
	"testing"

	"github.com/geul-org/nlgeul/pkg/rule"
)

func TestAddMisfitSuffixes(t *testing.T) {
	ix, err := newIndex(Options{Words: "testdata/words-suffix.tsv"})
	if err != nil {
		t.Fatal(err)
	}
	low := (1 - forceMisfit) / (1 + forceMisfit)
	for _, c := range []struct {
		name       string
		key        rune
		wrong, fit rune
	}{
		{"접미:률", '률', '산', '장'},
		{"접미:률", '률', '가', '격'},
		{"접미:율", '율', '장', '산'},
	} {
		if misfitsIn(ix.byKey[c.key], c.name) != 1 {
			t.Fatalf("%s: one reading against the norm, got %d", c.name, misfitsIn(ix.byKey[c.key], c.name))
		}
		e := misfitOf(ix.byKey[c.key], c.name)
		if e.gate != ix.suffixGate || e.class != classParticle || e.slot != rule.LinkSuffix {
			t.Fatal(c.name, e)
		}
		if v, _ := verdictOf(e.g, rule.Piece{Form: e.form, HasStem: true, Prev: c.wrong, Next: -1}, "", true); math.Abs(v-low) > 1e-9 {
			t.Errorf("%s after %q: %v, want %v", c.name, c.wrong, v, low)
		}
		if v, _ := verdictOf(e.g, rule.Piece{Form: e.form, HasStem: true, Prev: c.fit, Next: -1}, "", true); v > 0 {
			t.Errorf("%s after %q stands where its own form fits: %v", c.name, c.fit, v)
		}
		if v, _ := verdictOf(e.g, rule.Piece{Form: e.form, HasStem: true, Prev: 'A', Next: -1}, "", true); v > 0 {
			t.Errorf("%s after a Latin letter: %v", c.name, v)
		}
	}
	if misfitsIn(ix.byKey['당'], "접미:당") != 0 || misfitsIn(ix.byKey['용'], "접미:용") != 0 {
		t.Fatal("a suffix that attaches anywhere has no reading against the norm")
	}
	r, err := New(Options{Words: "testdata/words-suffix.tsv"})
	if err != nil {
		t.Fatal(err)
	}
	for in, want := range map[string]string{
		"출산률이 높다": "\n출산[ko:열쇠:체언]+률[ko:접미:률]+이[ko:주격:이]\n",
		"보장율이 높다": "\n보장[ko:열쇠:체언]+율[ko:접미:율]+이[ko:주격:이]\n",
		"보장률이 높다": "\n보장[ko:열쇠:체언]+률[ko:접미:률]+이[ko:주격:이]\n",
	} {
		if got := streamText(r, in); !strings.Contains(got, want) {
			t.Errorf("%s: no %q\n%s", in, want, got)
		}
	}
	if first := bestLines(r, "합격률이 높다"); len(first) == 0 || first[0] != "합격률[ko:열쇠:체언]+이[ko:주격:이]" || !strings.Contains(streamText(r, "합격률이 높다"), "\n합격[ko:열쇠:체언]+률[ko:접미:률]+이[ko:주격:이]\n") {
		t.Errorf("a word of the table stands first and the suffix reading behind it: %v\n%s", first, streamText(r, "합격률이 높다"))
	}
}
