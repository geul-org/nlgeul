//ff:func feature=parse type=helper control=sequence
//ff:what TestDateStopped — a word ends in a date that holds its last full stop when its last part is a stem named a date whose letters end in a full stop; a date with no full stop, such a date with a marker after it, a stem of another name that ends in a full stop, a marker alone, and no part are not
package parse

import "testing"

func TestDateStopped(t *testing.T) {
	date := Part{Text: "2005.3.1.", Name: nameOf(dateName), Stem: true}
	if !dateStopped([]Part{date}) {
		t.Fatal("a date with its full stop")
	}
	if dateStopped([]Part{{Text: "2005.3.1", Name: nameOf(dateName), Stem: true}}) {
		t.Fatal("no full stop")
	}
	if dateStopped([]Part{date, {Text: "부터", Name: Name{Kind: "보조사", Form: "부터"}}}) {
		t.Fatal("a marker after it")
	}
	if dateStopped([]Part{{Text: "X.Y.", Name: nameOf(runName), Stem: true}}) {
		t.Fatal("another name")
	}
	if dateStopped([]Part{{Text: ".", Name: nameOf(dateName)}}) || dateStopped(nil) {
		t.Fatal("no stem")
	}
}
