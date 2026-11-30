//ff:func feature=parse type=helper control=iteration dimension=1
//ff:what TestIsClosingKind — 맺음, 꾸밈 and 이름 (the labels closingLabel gives) are kinds of closings; 열쇠, a closed set's kind, a particle's kind and the empty kind are not
package parse

import "testing"

func TestIsClosingKind(t *testing.T) {
	for kind, want := range map[string]bool{
		"맺음": true, "꾸밈": true, "이름": true,
		"열쇠": false, "의존명사": false, "보조 용언": false, "관형격": false, "주격": false, "": false,
	} {
		if got := isClosingKind(kind); got != want {
			t.Errorf("%q: %v", kind, got)
		}
	}
}
