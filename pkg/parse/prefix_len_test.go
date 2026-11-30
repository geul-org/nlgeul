//ff:func feature=parse type=helper control=iteration dimension=1
//ff:what TestPrefixLen — the parts at the head of a word named 접두:<form> are counted up to the first part that is none: one before a stem, two when two stand there, none for a word that begins with its stem or with a marker of another kind, and none for no parts; a stem whose name is of that kind is not counted
package parse

import "testing"

func TestPrefixLen(t *testing.T) {
	pre := Part{Text: "개", Name: Name{prefixKind, "개"}}
	stem := Part{Text: "귀엽", Name: Name{"열쇠", "형용사"}, Stem: true}
	end := Part{Text: "다", Name: Name{"맺음", "다"}}
	for want, parts := range map[int][]Part{
		1: {pre, stem, end},
		2: {pre, pre, stem},
		0: {stem, end},
	} {
		if got := prefixLen(parts); got != want {
			t.Fatal(parts, got, want)
		}
	}
	if prefixLen(nil) != 0 || prefixLen([]Part{end, pre}) != 0 || prefixLen([]Part{{Text: "개", Name: Name{prefixKind, "개"}, Stem: true}}) != 0 {
		t.Fatal("none")
	}
	if prefixLen([]Part{pre}) != 1 {
		t.Fatal("prefixes alone")
	}
}
