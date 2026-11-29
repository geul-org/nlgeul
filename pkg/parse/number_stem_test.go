//ff:func feature=parse type=helper control=iteration dimension=1
//ff:what TestNumberStem — a number: a stem named 수, Sino-Korean letters, a native numeral; not another stem, nor a part that is no stem, nor a number written with a point (3.5), nor numbers a sign joins into a date or a range
package parse

import "testing"

func TestNumberStem(t *testing.T) {
	for _, p := range []Part{{Stem: true, Text: "3", Name: Name{Kind: "수"}}, {Stem: true, Text: "35", Name: Name{"수", "십진"}}, {Stem: true, Text: "삼십"}, {Stem: true, Text: "세"}, {Stem: true, Text: "①", Name: Name{"원", "수"}}, {Stem: true, Text: "n", Name: Name{"특수", "로마자"}}} {
		if !numberStem(p) {
			t.Fatal(p)
		}
	}
	for _, p := range []Part{{Stem: true, Text: "씨"}, {Text: "삼십"}, {Stem: true, Text: "3.5", Name: Name{"수", "십진"}}, {Stem: true, Text: "5.18", Name: Name{"수", "날짜"}}, {Stem: true, Text: "3~5", Name: Name{"수", "범위"}}} {
		if numberStem(p) {
			t.Fatal(p)
		}
	}
}
