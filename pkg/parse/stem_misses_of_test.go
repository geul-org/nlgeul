//ff:func feature=parse type=reader control=iteration dimension=1
//ff:what TestStemMissesOf — of the lines given only the stems' come back, in their order, each as its written form, right form and kind (not a closing's, not one kept with why); none for no lines; of the misses table (missesFile) 116 lines are stems, an index made with it holds them (stemMisses), 꺼 is the dependent noun 거 of the nominal kind, 맞기 the verb 맡기, and no closing written wrong (께, 슴) is among them
package parse

import (
	"slices"
	"testing"
)

func TestStemMissesOf(t *testing.T) {
	lines := []missLine{
		{wrong: "꺼", pieces: 1, stem: true, right: "거", kind: kindNominal},
		{wrong: "께", pieces: 1, closing: true, form: "께", name: "맺음:ㄹ게"},
		{wrong: "갈께", pieces: 2, why: "조각 여럿"},
		{wrong: "맞기", pieces: 1, stem: true, right: "맡기", kind: kindVerb},
	}
	if got := stemMissesOf(lines); !slices.Equal(got, []stemMiss{{"꺼", "거", kindNominal}, {"맞기", "맡기", kindVerb}}) {
		t.Fatal(got)
	}
	if got := stemMissesOf(nil); len(got) != 0 {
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
	held := stemMissesOf(all)
	if len(held) != 116 || !slices.Equal(held, ix.stemMisses) {
		t.Fatal(len(held), len(ix.stemMisses))
	}
	for _, want := range []stemMiss{{"꺼", "거", kindNominal}, {"맞기", "맡기", kindVerb}, {"해모글로빈", "헤모글로빈", kindNominal}} {
		if !slices.Contains(held, want) {
			t.Errorf("%+v not held", want)
		}
	}
	if slices.ContainsFunc(held, func(m stemMiss) bool { return m.wrong == "께" || m.wrong == "슴" }) {
		t.Fatal("a closing written wrong among the stems")
	}
}
