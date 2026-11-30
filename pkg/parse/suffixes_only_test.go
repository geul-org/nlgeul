//ff:func feature=parse type=helper control=iteration dimension=1
//ff:what TestSuffixesOnly — a tail of suffixes alone: every piece named 접미:…; not a tail with a particle among them, one with a piece fused into the stem, or one with no piece
package parse

import "testing"

func TestSuffixesOnly(t *testing.T) {
	for i, c := range []struct {
		t    tail
		want bool
	}{
		{tail{pieces: []piece{{text: "경", names: "접미:경"}}}, true},
		{tail{pieces: []piece{{text: "여", names: "접미:여"}, {text: "경", names: "접미:경"}}}, true},
		{tail{pieces: []piece{{text: "경", names: "접미:경"}, {text: "에", names: "부사격:에"}}}, false},
		{tail{pieces: []piece{{text: "경", names: "접미:경"}}, base: '하'}, false},
		{tail{}, false},
	} {
		if got := suffixesOnly(c.t); got != c.want {
			t.Errorf("case %d: %v", i, got)
		}
	}
}
