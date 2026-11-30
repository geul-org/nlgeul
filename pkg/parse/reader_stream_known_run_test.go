//ff:func feature=parse type=reader control=iteration dimension=1
//ff:what TestReaderStreamKnownRun — end to end with the small table of testdata: a word of the table written in Latin letters keeps the table's reading first (foo[ko:열쇠:체언], of[en:열쇠:전치사]) and has the reading as a run of letters behind it (foo[:열:영숫자], of[:열:영숫자]), with a particle and with the copula's dropped stem as well (foo[:열:영숫자]+(이)[ko:서술격:이(빠짐)]+다[ko:맺음:다]); a word of Hangul has no such reading
package parse

import (
	"strings"
	"testing"
)

func TestReaderStreamKnownRun(t *testing.T) {
	r, err := New(Options{Words: "testdata/words.tsv"})
	if err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		sentence, line string
		first, want    bool
	}{
		{"foo 마신다", "foo[ko:열쇠:체언]", true, true},
		{"foo 마신다", "\nfoo[:열:영숫자]\n", false, true},
		{"물 of 사과", "\nof[:열:영숫자]\n", false, true},
		{"foo를 마신다", "foo[ko:열쇠:체언]+를[ko:목적격:를]", true, true},
		{"foo를 마신다", "\nfoo[:열:영숫자]+를[ko:목적격:를]\n", false, true},
		{"그것은 foo다", "\nfoo[ko:열쇠:체언]+(이)[ko:서술격:이(빠짐)]+다[ko:맺음:다]\n", false, true},
		{"그것은 foo다", "\nfoo[:열:영숫자]+(이)[ko:서술격:이(빠짐)]+다[ko:맺음:다]\n", false, true},
		{"사과 마신다", "[:열:영숫자]", false, false},
	}
	for _, c := range cases {
		text := streamText(r, c.sentence)
		if c.first {
			text = "\n" + strings.Join(bestLines(r, c.sentence), "\n") + "\n"
		}
		if got := strings.Contains(text, c.line); got != c.want {
			t.Errorf("%s: %q read %v, want %v (first %v)\n%s", c.sentence, c.line, got, c.want, c.first, text)
		}
	}
}
