//ff:func feature=parse type=rule control=iteration dimension=1
//ff:what TestNewIndex — the index holds the words, particles, closings and slots, and a new word's verdict is the low positive 2/(1+forceNew)-1; with a word table its keys and layers are set, a word table or a misses table that cannot be read is an error, and so is a spacing rule that is not one of SpacingArticles; with a word table the new word's graph turns down a stem that ends in ㅆ with markers after it (떨어졌 before a predicate tail or particles), without one it does not, and it keeps 1/3 for such a stem with no marker (TailBare or none) and for a stem of another final consonant or none (곰갓, 떨어지); with a word table a graph the case exception table names that is no marker graph is an error, without one it is not asked
package parse

import (
	"math"
	"slices"
	"strings"
	"testing"

	"github.com/geul-org/nlgeul/pkg/rule"
)

func TestNewIndex(t *testing.T) {
	withWords, err := newIndex(Options{Words: "testdata/words.tsv"})
	if err != nil || withWords.layers != layerCost || len(withWords.lex) == 0 || withWords.kinds == nil {
		t.Fatal(err)
	}
	if two, _ := newIndex(Options{Words: "testdata/words.tsv", Layers: layerKind}); two.layers != layerKind {
		t.Fatal(two.layers)
	}
	if _, err := newIndex(Options{Words: "testdata/none.tsv"}); err == nil {
		t.Fatal("a missing word table accepted")
	}
	if _, err := newIndex(Options{Misses: "testdata/none.tsv"}); err == nil {
		t.Fatal("a missing misses table accepted")
	}
	if _, err := newIndex(Options{Spacing: []string{"99"}}); err == nil {
		t.Fatal("a spacing rule that is not one accepted")
	}
	if on, err := newIndex(Options{Spacing: []string{"41"}}); err != nil || !on.spacing["41"] || on.spacing["42"] {
		t.Fatal("a spacing rule is set", err)
	}
	ix, _ := newIndex(Options{})
	if ix.graphs < 200 || ix.total <= 0 || len(ix.words) == 0 || ix.stem == nil || math.Abs(ix.unknown-(2/(1+forceNew)-1)) > 1e-9 {
		t.Fatal(ix.graphs, ix.total, ix.unknown)
	}
	if v, why := verdictOf(withWords.stem, rule.Piece{Form: "떨어졌", Tail: rule.TailPred}, "", true); v > 0 || !slices.Contains(why, whyCoda) {
		t.Fatal("떨어졌 before a predicate tail", v, why)
	}
	if v, _ := verdictOf(withWords.stem, rule.Piece{Form: "떨어졌", Tail: rule.TailCase}, "", false); v > 0 {
		t.Fatal("떨어졌 before particles", v)
	}
	if v, _ := verdictOf(ix.stem, rule.Piece{Form: "떨어졌", Tail: rule.TailPred}, "", false); math.Abs(v-(2/(1+forceNew)-1)) > 1e-9 {
		t.Fatal("without a word table a stem that ends in ㅆ is not turned down", v)
	}
	for _, p := range []rule.Piece{{Form: "떨어졌", Tail: rule.TailBare}, {Form: "떨어졌"}, {Form: "떨어지", Tail: rule.TailPred}, {Form: "곰갓", Tail: rule.TailPred}} {
		if v, why := verdictOf(withWords.stem, p, "", true); math.Abs(v-(2/(1+forceNew)-1)) > 1e-9 || len(why) != 0 {
			t.Fatal(p, v, why)
		}
	}
	useCases(t, "testdata/case-exceptions-bad.tsv")
	if _, err := newIndex(Options{Words: "testdata/words.tsv"}); err == nil || !strings.Contains(err.Error(), `"맺음:소오": 색인에 이 이름의 표지 그래프도 문장 규칙도 없다`) {
		t.Fatal(err)
	}
	if _, err := newIndex(Options{}); err != nil {
		t.Fatal(err)
	}
}
