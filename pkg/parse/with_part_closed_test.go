//ff:func feature=parse type=helper control=sequence
//ff:what TestWithPartClosed — the part given takes the place of the first part of word k only: the parts after it (the marks that close a sign read as a word of its own) are kept, and the candidate given is not changed
package parse

import "testing"

func TestWithPartClosed(t *testing.T) {
	br := Branch{Words: []Eojeol{{Parts: []Part{{Text: "?", Name: Name{Kind: midName}}, {Text: "…", Name: nameOf(ellipsisName)}}}}}
	got := withPart(br, 0, Part{Text: "?", Name: nameOf("기호:물음표")})
	if p := got.Words[0].Parts; len(p) != 2 || p[0].Name != nameOf("기호:물음표") || p[1].Text != "…" || p[1].Name != nameOf(ellipsisName) {
		t.Fatal(got)
	}
	if br.Words[0].Parts[0].Name != nameOf(midName) {
		t.Fatal("changed", br)
	}
}
