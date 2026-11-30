//ff:func feature=parse type=reader control=iteration dimension=1
//ff:what TestFractionWord — a word whose stem is two numbers joined by a slash is sent up with the stem as three parts (the number before the slash, the stem; the slash, named 기호:빗금; the number after it) and the parts after the stem as they are; a word with another stem, a part named 나눔 with a form, a part that is no stem, a stem whose letters are no two numbers and one slash and a word with no part are given back as they are, and the word given is not changed
package parse

import "testing"

func TestFractionWord(t *testing.T) {
	in := Eojeol{Parts: []Part{{Text: "5/12", Name: Name{Kind: fractionKind}, Stem: true}, {Text: "%", Name: Name{"단위", "퍼센트"}}, {Text: "의", Name: Name{"관형격", "의"}}}, End: 6}
	got := fractionWord(in)
	if got.String() != "5[:수:십진]+/[:기호:빗금]+12[:수:십진]+%[ko:단위:퍼센트]+의[ko:관형격:의]" || got.End != 6 {
		t.Fatal(got.String(), got.End)
	}
	if !got.Parts[0].Stem || got.Parts[1].Stem || got.Parts[2].Stem || got.Parts[3].Stem {
		t.Fatal("the first number is the stem", got.Parts)
	}
	if len(in.Parts) != 3 || in.Parts[0].Text != "5/12" {
		t.Fatal("the word given is changed", in.Parts)
	}
	for text, want := range map[string]string{
		"34/1,000": "34[:수:십진]+/[:기호:빗금]+1,000[:수:십진]",
		"1.5/100":  "1.5[:수:십진]+/[:기호:빗금]+100[:수:십진]",
		"-1/3":     "-1[:부호:음]+/[:기호:빗금]+3[:수:십진]",
		"제1/3":     "제1[ko:차례:십진]+/[:기호:빗금]+3[:수:십진]",
	} {
		if got := fractionWord(Eojeol{Parts: []Part{{Text: text, Name: Name{Kind: fractionKind}, Stem: true}}}); got.String() != want {
			t.Errorf("%q: %s", text, got.String())
		}
	}
	for _, w := range []Eojeol{
		{},
		{Parts: []Part{{Text: "1/3", Stem: true}}},
		{Parts: []Part{{Text: "1/3", Name: Name{"수", "날짜"}, Stem: true}}},
		{Parts: []Part{{Text: "1/3", Name: Name{fractionKind, "/"}, Stem: true}}},
		{Parts: []Part{{Text: "1/3", Name: Name{Kind: fractionKind}}}},
		{Parts: []Part{{Text: "1/3~4", Name: Name{Kind: fractionKind}, Stem: true}}},
	} {
		if got := fractionWord(w); got.String() != w.String() || len(got.Parts) != len(w.Parts) {
			t.Fatal(w.String(), got.String())
		}
	}
}
