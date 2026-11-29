//ff:func feature=parse type=helper control=sequence
//ff:what TestWithPart — a copy of a candidate has the part given as its word k of one part, and the candidate itself is not changed
package parse

import "testing"

func TestWithPart(t *testing.T) {
	br := Branch{Words: []Eojeol{{Parts: []Part{{Text: "가"}}}, {Parts: []Part{{Text: "x"}}}}, Pref: -2}
	got := withPart(br, 1, Part{Text: "·"})
	if len(got.Words[1].Parts) != 1 || got.Words[1].Parts[0].Text != "·" || got.Words[0].Parts[0].Text != "가" || got.Pref != -2 {
		t.Fatal(got)
	}
	if len(br.Words[1].Parts) != 1 || br.Words[1].Parts[0].Text != "x" {
		t.Fatal("changed", br)
	}
}
