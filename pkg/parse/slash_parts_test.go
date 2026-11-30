//ff:func feature=parse type=helper control=sequence
//ff:what TestSlashParts — each candidate of a slash read as a word of its own is one part of the slash named as the candidate is, in order (/[:기호:빗금]); no candidate gives no part
package parse

import "testing"

func TestSlashParts(t *testing.T) {
	got := slashParts([]markCandidate{{slashName, 1}})
	if len(got) != 1 || got[0].Text != "/" || got[0].Name != (Name{"기호", "빗금"}) || got[0].Stem {
		t.Fatal(got)
	}
	if got := slashParts(nil); len(got) != 0 {
		t.Fatal(got)
	}
}
