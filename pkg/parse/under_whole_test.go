//ff:func feature=parse type=reader control=sequence
//ff:what TestUnderWhole — the letters are read otherwise by the tables when they are a word of the word table (마신), a word of a closed set (것), a fused form of the table of contracts (건), or when the stem is a predicate's stem of the word table as well (선: 서); 고양일 with the stem 고양이 is not
package parse

import "testing"

func TestUnderWhole(t *testing.T) {
	sc := wordsScan("마신 것 건 선 고양일", layerCost)
	if !sc.underWhole(0, 2, "마시") {
		t.Fatal("마신 is a word of the word table")
	}
	if !sc.underWhole(3, 4, "거") {
		t.Fatal("것 is a word of a closed set")
	}
	if !sc.underWhole(5, 6, "거") {
		t.Fatal("건 is a fused form of the table of contracts")
	}
	if !sc.underWhole(7, 8, "서") {
		t.Fatal("서 is a verb's stem too")
	}
	if sc.underWhole(9, 12, "고양이") {
		t.Fatal("고양일 is read by no table")
	}
}
