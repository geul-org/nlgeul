//ff:func feature=parse type=reader control=iteration dimension=1
//ff:what TestDateWordsStream — a date written with full stops is read with its last full stop as one piece, at a unit's end, in a bracket, before a particle and before a suffix, and the date with the full stop as a piece of its own is not read; the other readings of the numbers keep the full stop as a mark of its own (a version, a decimal, a time); numbers that are no date, a date joined by hyphens, and a date with no full stop are read as before
package parse

import (
	"strings"
	"testing"
)

func TestDateWordsStream(t *testing.T) {
	r := streamReader(t, "words-stream.tsv")
	for _, c := range []struct {
		text, piece string
		want        bool
	}{
		{"2005.3.1.", "\n2005.3.1.[:수:날짜]\n", true}, {"2005.3.1.", "\n2005.3.1[:열:버전]", true}, {"2005.3.1.", "2005.3.1[:수:날짜]", false},
		{"2013.10.", "\n2013.10.[:수:날짜]\n", true}, {"2013.10.", "\n2013.10[:수:십진]", true}, {"2013.10.", "\n2013.10[:열:버전]", true}, {"2013.10.", "2013.10[:수:날짜]", false},
		{"11.20.", "\n11.20.[:수:날짜]\n", true}, {"11.20.", "\n11.20[:수:십진]", true}, {"11.20.", "\n11.20[:수:시각]", true}, {"11.20.", "11.20[:수:날짜]", false},
		{"(2005.3.1.)", "\n2005.3.1.[:수:날짜]\n", true}, {"(2005.3.1.)", "2005.3.1[:수:날짜]", false},
		{"2005.3.1.부터", "\n2005.3.1.[:수:날짜]+부터[ko:보조사:부터]\n", true}, {"2005.3.1.부터", "\n2005.3.1[:열:버전]+.[:기호:마침표]+부터[ko:보조사:부터]\n", true}, {"2005.3.1.부터", "2005.3.1[:수:날짜]", false},
		{"1.28.은", "\n1.28.[:수:날짜]+은[ko:보조사:은]\n", true}, {"1.28.은", "\n1.28[:수:십진]+.[:기호:마침표]+은[ko:보조사:은]\n", true}, {"1.28.은", "1.28[:수:날짜]", false},
		{"13.40.", "\n13.40[:수:십진]", true}, {"13.40.", "\n.[:기호:마침표]\n", true}, {"13.40.", "13.40.[", false},
		{"2005-3-1.", "\n2005-3-1[:수:날짜]", true}, {"2005-3-1.", "\n.[:기호:마침표]\n", true}, {"2005-3-1.", "2005-3-1.[", false},
		{"2005.3.1", "\n2005.3.1[:수:날짜]\n", true}, {"2005.3.1", "2005.3.1.[", false},
	} {
		if got := streamText(r, c.text); strings.Contains(got, c.piece) != c.want {
			t.Errorf("%s: %q, want %v\n%s", c.text, c.piece, c.want, got)
		}
	}
}
