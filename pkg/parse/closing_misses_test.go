//ff:func feature=parse type=reader control=iteration dimension=1
//ff:what TestClosingMisses — of the lines given only the closings' come back, in their order, each as the written form's syllables and lead and the right closing's name; none for no lines; of the misses table (missesFile) 18 lines are closings, an index made with it holds them (typoClosings), 께 is there under ㄹ and whole for ㄹ게 (whole, read only after a vowel as in 주께), 슴 for the nominal 음, 읍니다 for 습니다
package parse

import (
	"slices"
	"testing"

	"github.com/geul-org/nlgeul/pkg/rule"
)

func TestClosingMisses(t *testing.T) {
	lines := []missLine{
		{wrong: "ㄹ께", pieces: 1, closing: true, form: "께", lead: jongL, name: "맺음:ㄹ게"},
		{wrong: "꺼", pieces: 1, stem: true, right: "거", kind: kindNominal},
		{wrong: "에", pieces: 1, why: "맺음도 아닌"},
		{wrong: "슴", pieces: 1, closing: true, form: "슴", name: "이름:음"},
	}
	if got := closingMisses(lines); !slices.Equal(got, []typoClosing{{"께", jongL, "맺음:ㄹ게"}, {"슴", 0, "이름:음"}}) {
		t.Fatal(got)
	}
	if got := closingMisses(nil); len(got) != 0 {
		t.Fatal(got)
	}
	all, err := loadMisses(missesFile)
	if err != nil {
		t.Fatal(err)
	}
	ix, err := newIndex(Options{Misses: missesFile})
	if err != nil {
		t.Fatal(err)
	}
	held := closingMisses(all)
	if len(held) != 18 || !slices.Equal(held, ix.typoClosings) {
		t.Fatal(len(held), len(ix.typoClosings))
	}
	for _, want := range []typoClosing{{"께", jongL, "맺음:ㄹ게"}, {"께", 0, "맺음:ㄹ게"}, {"슴", 0, "이름:음"}, {"읍니다", 0, "맺음:습니다"}} {
		if !slices.Contains(held, want) {
			t.Errorf("%+v not held", want)
		}
	}
	right := closingByName("맺음:ㄹ게")
	if e := typoClosingEntry(right, typoClosing{"께", 0, "맺음:ㄹ게"}); e.after != rule.AfterVowel || e.right != "(ㄹ)게" {
		t.Fatal("께 whole stands where ㄹ would be under the syllable before it", e.after, e.right)
	}
	if e := typoClosingEntry(right, typoClosing{"께", jongL, "맺음:ㄹ게"}); e.after != rule.AfterAny || e.wrote != "ㄹ께" {
		t.Fatal(e.after, e.wrote)
	}
}
