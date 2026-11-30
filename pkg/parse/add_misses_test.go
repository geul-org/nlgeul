//ff:func feature=parse type=rule control=sequence
//ff:what TestAddMisses — with a word table the stems of the misses table (missesFile) are the misspelt forms by their written form (꺼 the nominal 거, 맞기 the verb 맡기, 해모글로빈 the nominal 헤모글로빈; 116 forms, no closing written wrong among them), and with no word table or no misses table there are none; lines with the same two forms join their kinds, a line with another right form follows in the order of the lines
package parse

import (
	"slices"
	"testing"
)

func TestAddMisses(t *testing.T) {
	ix, err := newIndex(Options{Words: "testdata/words-typo.tsv", Misses: missesFile})
	if err != nil {
		t.Fatal(err)
	}
	if len(ix.typos) != 116 || !slices.Equal(ix.typos["꺼"], []typo{{"거", kindNominal}}) || !slices.Equal(ix.typos["맞기"], []typo{{"맡기", kindVerb}}) || !slices.Equal(ix.typos["해모글로빈"], []typo{{"헤모글로빈", kindNominal}}) {
		t.Fatal(len(ix.typos), ix.typos["꺼"], ix.typos["맞기"], ix.typos["해모글로빈"])
	}
	if ix.typos["께"] != nil || ix.typos["슴"] != nil {
		t.Fatal("a closing written wrong is no stem")
	}
	bare, err := newIndex(Options{Misses: missesFile})
	if err != nil || len(bare.typos) != 0 {
		t.Fatal("no word table", bare.typos, err)
	}
	unmissed, err := newIndex(Options{Words: "testdata/words-typo.tsv"})
	if err != nil || len(unmissed.typos) != 0 {
		t.Fatal("no misses table", unmissed.typos, err)
	}
	made := &index{typos: map[string][]typo{}, stemMisses: []stemMiss{{"꺼", "거", kindNominal}, {"갯수", "개수", kindNominal}, {"꺼", "거", kindVerb}, {"꺼", "것", kindNominal}}}
	made.addMisses()
	if len(made.typos) != 2 || !slices.Equal(made.typos["꺼"], []typo{{"거", kindNominal | kindVerb}, {"것", kindNominal}}) || !slices.Equal(made.typos["갯수"], []typo{{"개수", kindNominal}}) {
		t.Fatal(made.typos)
	}
}
