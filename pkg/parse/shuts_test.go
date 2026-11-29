//ff:func feature=parse type=helper control=sequence
//ff:what TestShuts — a sign of a pair may close when one of its candidates is a closing one, at any depth; candidates that only open, or none, do not
package parse

import "testing"

func TestShuts(t *testing.T) {
	if !shuts([]pairing{{openName, 1, 1}, {shutName, 1, 0.5}}) {
		t.Fatal("one closing candidate among them")
	}
	if shuts([]pairing{{openName, 1, 1}}) || shuts(nil) {
		t.Fatal("no closing candidate")
	}
}
