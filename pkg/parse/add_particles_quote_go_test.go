//ff:func feature=parse type=reader control=iteration dimension=1
//ff:what TestAddParticlesQuoteGo — the particle of quotation 고 is read right after a closing quotation mark beside the closing 고, which stays first (a quoted sentence and a quoted word alike: the particle has no count), and a particle goes on after it; right after a quotation mark drawn as an opening one that closes it is read too; it is not read after a closing bracket, after a space, nor on a stem
package parse

import (
	"strings"
	"testing"
)

func TestAddParticlesQuoteGo(t *testing.T) {
	r := streamReader(t, "words-stream.tsv")
	for _, c := range []struct {
		text, piece string
		want        bool
	}{
		{"\"곰이다\"고 한다", "\n+고[ko:부사격:고]\n", true}, {"\"곰이다\"고 한다", "\n+고[ko:맺음:고]\n", true},
		{"'곰'고 '물'이다", "\n+고[ko:부사격:고]\n", true}, {"'곰'고 '물'이다", "\n+고[ko:맺음:고]\n", true},
		{"\"곰이다\"고는 한다", "\n+고[ko:부사격:고]+는[ko:보조사:는]\n", true},
		{"곰이다“고 한다", "\n+고[ko:부사격:고]\n", true},
		{"(곰이다)고 한다", "[ko:부사격:고]", false}, {"(곰이다)고 한다", "\n+고[ko:맺음:고]\n", true},
		{"\"곰이다\" 고 한다", "[ko:부사격:고]", false},
		{"곰이다고 한다", "[ko:부사격:고]", false},
	} {
		if got := streamText(r, c.text); strings.Contains(got, c.piece) != c.want {
			t.Errorf("%s: %q, want %v\n%s", c.text, c.piece, c.want, got)
		}
	}
	for _, c := range streamContests(r, "\"곰이다\"고 한다") {
		if c.Text == "고" && c.Branches[0].String() != "+고[ko:맺음:고]" {
			t.Errorf("the closing stays first: %q", c.Branches[0].String())
		}
	}
}
