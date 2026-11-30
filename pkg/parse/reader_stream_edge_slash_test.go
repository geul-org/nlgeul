//ff:func feature=parse type=reader control=iteration dimension=1
//ff:what TestReaderStreamEdgeSlash — end to end with no word table: a slash at a unit's edge is /[:기호:빗금] after Latin letters (before a comma too), after a closing quote and alone; a slash between Latin letters stays inside the path first (a/b[:열:URI]), and the same letters are also read as two words with the sign between them (a /[:기호:빗금] b: the other reading of two runs joined by one slash)
package parse

import (
	"strings"
	"testing"
)

func TestReaderStreamEdgeSlash(t *testing.T) {
	r, err := New(Options{})
	if err != nil {
		t.Fatal(err)
	}
	cases := []struct{ sentence, has, not string }{
		{"docs/, tests/ 폴더", "\n/[:기호:빗금]\n", "\n/\n"},
		{"\"좋다\"/ 나쁘다", "\n/[:기호:빗금]\n", "\n/\n"},
		{"가 / 나", "\n/[:기호:빗금]\n", "\n/\n"},
		{"ab/cd를 연다.", "ab/cd[:열:URI]+를[ko:목적격:를]", "\n/\n"},
		{"ab/cd를 연다.", "\nab[:열:영숫자] /[:기호:빗금] cd[:열:영숫자]+를[ko:목적격:를]\n", "\n/\n"},
	}
	for _, c := range cases {
		got := streamText(r, c.sentence)
		if !strings.Contains(got, c.has) || strings.Contains(got, c.not) {
			t.Errorf("%q: want %q and no %q\n%s", c.sentence, c.has, c.not, got)
		}
	}
}
