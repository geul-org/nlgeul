//ff:func feature=parse type=reader control=sequence
//ff:what TestCloseAtom — a run of digits is named a number and its end kept; a number with a sign at its front begins at the sign, and so does one with 제 right before it at a word's head (named 차례 too, and its end noted as one after 제); 제 after a syllable is left out; a run that is no number keeps no name; two numbers a slash joins keep the name of a fraction, and letters a slash joined that are no two numbers and one slash lose it (fractionNames)
package parse

import "testing"

func TestCloseAtom(t *testing.T) {
	sc := scanOf("-30 ab")
	if a := sc.atoms[0]; a.end != 3 || atomNames(a) != "부호:음,수" || !a.num || !sc.numEnds[3] || sc.ordEnds[3] || !sc.inside[1] || !sc.inside[2] {
		t.Fatal(sc.atoms)
	}
	if a := sc.atoms[4]; a.end != 6 || atomNames(a) != "" || a.num || sc.numEnds[6] {
		t.Fatal(sc.atoms)
	}
	sc = scanOf("제1항")
	if a := sc.atoms[0]; a.end != 2 || atomNames(a) != "차례:십진,수" || !a.num || !sc.numEnds[2] || !sc.ordEnds[2] || !sc.inside[1] {
		t.Fatal(sc.atoms)
	}
	sc = scanOf("문제1")
	if a, ok := sc.atoms[2]; !ok || a.end != 3 || atomNames(a) != numName || sc.ordEnds[3] {
		t.Fatal(sc.atoms)
	}
	sc = scanOf("1/3")
	if a := sc.atoms[0]; a.end != 3 || atomNames(a) != fractionKind+",수:날짜" || !a.num {
		t.Fatal("two numbers and one slash keep the name of a fraction", sc.atoms)
	}
	sc = scanOf("1/3~4")
	if a := sc.atoms[0]; a.end != 5 || atomNames(a) != "수:날짜,"+rangeName || !a.num {
		t.Fatal("other letters lose it", sc.atoms)
	}
	sc = scanOf("1,000")
	if a := sc.atoms[0]; a.end != 5 || atomNames(a) != numName || !a.num {
		t.Fatal(sc.atoms)
	}
}
