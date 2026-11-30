//ff:func feature=parse type=reader control=iteration dimension=1
//ff:what TestReaderStreamPlainSigns — with no word table, signs no candidate stands for come up as their letters with no name: x < y and A -> B have < and -> as lines of their own, 5'10" is the word 5'10 and a ", 가,나 keeps the candidate with the comma as a word of its own (가 ,[:기호:쉼표] 나) beside the whole word and the candidate with 나 as a particle
package parse

import (
	"strings"
	"testing"
)

func TestReaderStreamPlainSigns(t *testing.T) {
	r, err := New(Options{})
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		in   string
		want []string
	}{
		{"x < y", []string{"x[:열:영숫자]", "<", "y[:열:영숫자]"}},
		{"A -> B", []string{"A[:열:영숫자]", "->", "B[:열:영숫자]"}},
		{"5'10\"", []string{"5'10[ko:추정:체언]", "\""}},
		{"가,나", []string{"가,[ko:추정:체언]+나[ko:보조사:나]", "가,나[ko:추정:체언]\t", "가[ko:추정:체언] ,[:기호:쉼표] 나[ko:추정:용언]+(아)[ko:맺음:어(합침)]"}},
	} {
		lines := scoredLines(r, c.in)
		if miss := missingLine(lines, c.want); miss != "" {
			t.Errorf("%q: no line starts with %q in order, in\n%s", c.in, miss, strings.Join(lines, "\n"))
		}
	}
}
