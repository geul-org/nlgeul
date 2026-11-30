//ff:func feature=parse type=reader control=iteration dimension=2
//ff:what TestReaderStreamTypo — end to end with the word table of testdata, which has the right form of a misspelt form the misses table (missesFile) gives (맞기 for 맡기): the misspelt stem is printed as the right form with 오타정정 and the written form, below the same tail written right, with the candidates it had before still there (the new word, the verb and the naming 기 with the particle); a bare 맞기 and 맞기가 have no such candidate; the right form is printed as before; with no word table, or with a word table that has no line of 맡기, there is none either
package parse

import (
	"strings"
	"testing"
)

func TestReaderStreamTypo(t *testing.T) {
	typoed, err := New(Options{Words: "testdata/words-typo.tsv", Misses: missesFile})
	if err != nil {
		t.Fatal(err)
	}
	plain, err := New(Options{Words: "testdata/words.tsv", Misses: missesFile})
	if err != nil {
		t.Fatal(err)
	}
	bare, err := New(Options{Misses: missesFile})
	if err != nil {
		t.Fatal(err)
	}
	const mark = "오타정정:맞기]"
	cases := []struct {
		sentence string
		has      []string
		lacks    []string
	}{
		{"맞겨", []string{"\n맡기[ko:열쇠:동사,오타정정:맞기]+(어)[ko:맺음:어(합침)]\t성립 0.67", "\n맞겨[ko:추정:체언]\t성립 0.41"}, nil},
		{"맞겼다", []string{"\n맡기[ko:열쇠:동사,오타정정:맞기]+(었)[ko:선어말:ㅆ]+다[ko:맺음:다]\t성립 0.67"}, nil},
		{"맞기고", []string{"\n맡기[ko:열쇠:동사,오타정정:맞기]+고[ko:맺음:고]\t성립 0.67", "\n맞기[ko:추정:용언]+고[ko:맺음:고]\t성립 0.41"}, nil},
		{"맞기는", []string{"\n맡기[ko:열쇠:동사,오타정정:맞기]+는[ko:꾸밈:는]\t성립 0.67", "\n맞[ko:열쇠:동사]+기[ko:이름:기]+는[ko:보조사:는]\t성립 1.00", "\n맞기[ko:추정:체언]+는[ko:보조사:는]\t성립 0.41"}, nil},
		{"맞긴다", []string{"\n맡기[ko:열쇠:동사,오타정정:맞기]+(ㄴ)다[ko:맺음:ㄴ다]\t성립 0.67"}, nil},
		{"맞기면", []string{"\n맡기[ko:열쇠:동사,오타정정:맞기]+면[ko:맺음:면]\t성립 0.67"}, nil},
		{"맞겨서", []string{"\n맡기[ko:열쇠:동사,오타정정:맞기]+(어)서[ko:맺음:어서(합침)]\t성립 0.67"}, nil},
		{"맞겨줘", []string{"\n맡기[ko:열쇠:동사,오타정정:맞기]+(어)[ko:맺음:어(합침)] 주[ko:보조 용언:주]+(어)[ko:맺음:어(합침)]\t성립 0.67"}, nil},
		{"일을 맞겨.", []string{"\n맡기[ko:열쇠:동사,오타정정:맞기]+(어)[ko:맺음:어(합침)]\t성립 0.67"}, nil},
		{"맞기", []string{"\n맞[ko:열쇠:동사]+기[ko:이름:기]\t성립 1.00"}, []string{mark}},
		{"맞기가", []string{"\n맞[ko:열쇠:동사]+기[ko:이름:기]+가[ko:주격:가]\t성립 1.00"}, []string{mark}},
		{"맡겨", []string{"\n맡기[ko:열쇠:동사]+(어)[ko:맺음:어(합침)]\t성립 1.00"}, []string{mark, "오타정정"}},
		{"맡기고", []string{"\n맡기[ko:열쇠:동사]+고[ko:맺음:고]\t성립 1.00"}, []string{mark, "오타정정"}},
	}
	for _, c := range cases {
		got := scoredText(typoed, c.sentence)
		for _, want := range c.has {
			if !strings.Contains(got, want) {
				t.Errorf("%s: missing %q in\n%s", c.sentence, want, got)
			}
		}
		for _, no := range c.lacks {
			if strings.Contains(got, no) {
				t.Errorf("%s: %q in\n%s", c.sentence, no, got)
			}
		}
	}
	for _, other := range []*Reader{plain, bare} {
		for _, s := range []string{"맞겨", "맞겼다", "맞기고", "맞기는", "맞긴다", "맞기면", "맞겨서", "맞겨줘", "맞기", "맞기가"} {
			if got := scoredText(other, s); strings.Contains(got, "오타정정") {
				t.Errorf("%s: no misspelt form is given, in\n%s", s, got)
			}
		}
	}
}
