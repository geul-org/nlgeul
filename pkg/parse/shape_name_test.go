//ff:func feature=parse type=helper control=sequence
//ff:what TestShapeName — a candidate the tables of special letters give a sign is named as nameOf reads it; a heading read through the letter a sign writes is named with one sign
package parse

import "testing"

func TestShapeName(t *testing.T) {
	if got := shapeName(headingName); got != (Name{"제목", "1"}) {
		t.Fatal(got)
	}
	if got := shapeName("전각:기호"); got != (Name{"전각", "기호"}) {
		t.Fatal(got)
	}
	if got := shapeName("기호:샵"); got != (Name{"기호", "샵"}) {
		t.Fatal(got)
	}
	if got := shapeName(""); got != (Name{}) {
		t.Fatal(got)
	}
}
