//ff:func feature=parse type=helper control=sequence
//ff:what TestStopWord — a mark as a word of its own: one part that is no stem, named as the mark is, ending where the word ends, with the mark's verdict and preference and its letters as its signature
package parse

import "testing"

func TestStopWord(t *testing.T) {
	e := stopWord(piece{text: "…", names: ellipsisName, verdict: 0.5}, 7)
	if e.end != 7 || e.word.End != 7 || e.verdict != 0.5 || e.pref != 0 || len(e.word.Parts) != 1 {
		t.Fatal(e)
	}
	p := e.word.Parts[0]
	if p.Text != "…" || p.Name != nameOf(ellipsisName) || p.Stem || p.Hidden != "" {
		t.Fatal("the mark's part", p)
	}
	if e.sig != "…[:기호:줄임표]" || e.adn || e.det || e.conn || e.kind != 0 {
		t.Fatal("the signature and nothing else", e)
	}
}
