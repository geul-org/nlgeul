//ff:func feature=parse type=reader control=iteration dimension=1
//ff:what TestReaderStreamPathSlot — end to end: a path that holds a name in curly brackets right after a slash is one piece (with its last slash, with a particle after it, with a file's name after the brackets, in a path of two slashes with no head), a path that begins with ~/ right onto a Hangul syllable is a word of its own after that syllable; curly brackets after one name and a slash, or with no path before them, are signs of a pair as before, and a tilde between two words of Hangul is no path
package parse

import (
	"strings"
	"testing"
)

func TestReaderStreamPathSlot(t *testing.T) {
	r, err := New(Options{Words: "testdata/words.tsv"})
	if err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		sentence, line string
		want           bool
	}{
		{"~/ab/cd/{partId}/ 마신다", "\n~/ab/cd/{partId}/[:열:URI]\n", true},
		{"/ab/cd/{id}를 마신다", "\n/ab/cd/{id}[:열:URI]+를[ko:목적격:를]\n", true},
		{"ab/cd/{name}/main.go 마신다", "\nab/cd/{name}/main.go[:열:URI]\n", true},
		{"(~/ab/{id}) 마신다", "\n~/ab/{id}[:열:URI]\n", true},
		{"ab/{id} 마신다", "\n{[:열기:1]\n", true},
		{"물 {id} 마신다", "\n{[:열기:1]\n", true},
		{"물~/.ab/cd/ef.md 마신다", "\n~/.ab/cd/ef.md[:열:URI]\n", true},
		{"물~/ab를 마신다", "\n~/ab[:열:URI]+를[ko:목적격:를]\n", true},
		{"물~/ab를 마신다", "\n물[ko:열쇠:체언]\n", true},
		{"물~사과", "[:열:URI]", false},
	}
	for _, c := range cases {
		if text := streamText(r, c.sentence); strings.Contains(text, c.line) != c.want {
			t.Errorf("%s: %q read %v, want %v\n%s", c.sentence, c.line, !c.want, c.want, text)
		}
	}
}
