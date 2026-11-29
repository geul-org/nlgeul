//ff:func feature=parse type=helper control=sequence
//ff:what TestCutStem — a whole run cut before its digits is no stem of a piece read after a number (box12 under 개 the unit, under 여): the stem that is the digits alone is, and so is the run under any other piece, a tail with no piece or with an empty piece, and a run cut at a Latin unit (it ends in no number)
package parse

import "testing"

func TestCutStem(t *testing.T) {
	sc := scanOf("box12개")
	unit := []piece{{text: "개", names: "단위:개"}}
	if !sc.cutStem(0, tail{start: 5, pieces: unit}) || !sc.cutStem(0, tail{start: 5, pieces: []piece{{text: "여", names: overName}}}) {
		t.Fatal("the whole run under a piece read after a number")
	}
	if sc.cutStem(3, tail{start: 5, pieces: unit}) {
		t.Fatal("the digits alone")
	}
	if sc.cutStem(0, tail{start: 5, pieces: []piece{{text: "개", names: "열쇠:체언"}}}) || sc.cutStem(0, tail{start: 5, pieces: []piece{{text: "를", names: "목적격:를"}}}) {
		t.Fatal("a piece that is not read after a number")
	}
	if sc.cutStem(0, tail{start: 5}) || sc.cutStem(0, tail{start: 5, pieces: []piece{{names: "꾸밈:ㄴ"}}}) {
		t.Fatal("no piece, or a piece of no letters")
	}
	if scanOf("20ms").cutStem(0, tail{start: 4, pieces: unit}) {
		t.Fatal("a run cut at a Latin unit")
	}
}
