//ff:func feature=parse type=reader control=iteration dimension=1
//ff:what TestReaderStreamAngle — with no word table, < and > are read as a sign of a pair beside their letters: <명사>은 gives 열기:1 or the letter, and 닫기:1+보조사 beside + 보조사 and the whole; a > with nothing written onto it is 닫기:1 or the letter; a particle that the closing candidate cannot take stays in the whole word
package parse

import (
	"strings"
	"testing"
)

func TestReaderStreamAngle(t *testing.T) {
	r, err := New(Options{})
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		in   string
		want []string
	}{
		{"<명사>은", []string{"<[:열기:1]\t성립 1.00", "<\t성립 1.00", "명사[ko:추정:체언]", ">[:닫기:1]\t성립 1.00", ">\t성립 1.00", "+은[ko:보조사:은]\t성립 1.00", "은[ko:추정:체언]\t성립 0.41"}},
		{"<명사>은과 큰 것", []string{"명사[ko:추정:체언]", "은[ko:추정:체언]+과[ko:부사격:과]", "은과[ko:추정:체언]", "+은[ko:보조사:은] 고[ko:추정:용언]+(아)[ko:맺음:어(합침)]", "큰[ko:추정:체언]", "것"}},
		{"<알맞은 제목>.txt로 보관", []string{"알맞은[ko:추정:체언]", "제목[ko:추정:체언]", ">[:닫기:1]\t성립 1.00", ">\t성립 1.00", ".txt[:열:영숫자]+로[ko:부사격:로]", "보관[ko:추정:체언]"}},
	} {
		lines := scoredLines(r, c.in)
		if miss := missingLine(lines, c.want); miss != "" {
			t.Errorf("%q: no line starts with %q in order, in\n%s", c.in, miss, strings.Join(lines, "\n"))
		}
	}
}
