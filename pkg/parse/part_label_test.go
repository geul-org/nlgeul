//ff:func feature=parse type=helper control=sequence
//ff:what TestPartLabel — a stem no table knows is called 새 낱말; a known stem and a marker are called by their candidates, a stem written wrong with the form it is written in, and signs with no name by their letters
package parse

import "testing"

func TestPartLabel(t *testing.T) {
	if got := (Part{Text: "마신", Stem: true}).Label(); got != "새 낱말" {
		t.Fatalf("new word: %q", got)
	}
	if got := (Part{Text: "물", Stem: true, Name: Name{"열쇠", "체언"}}).Label(); got != "ko:열쇠:체언" {
		t.Fatalf("known stem: %q", got)
	}
	if got := (Part{Text: "맡기", Written: "맞기", Stem: true, Name: Name{"열쇠", "동사"}}).Label(); got != "ko:열쇠:동사,오타정정:맞기" {
		t.Fatalf("written wrong: %q", got)
	}
	if got := (Part{Text: "->", Stem: true}).Label(); got != "->" {
		t.Fatalf("signs with no name: %q", got)
	}
	if got := (Part{Text: "'"}).Label(); got != "" {
		t.Fatalf("a marker with no name: %q", got)
	}
	if got := (Part{Text: "(", Stem: true, Name: Name{"열기", "2"}, Depth: 2}).Label(); got != ":열기:2" {
		t.Fatalf("a sign of a pair: %q", got)
	}
	if got := (Part{Text: "가", Name: Name{"주격", "가"}}).Label(); got != "ko:주격:가" {
		t.Fatalf("marker: %q", got)
	}
}
