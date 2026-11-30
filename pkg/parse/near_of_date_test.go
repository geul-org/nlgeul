//ff:func feature=parse type=helper control=sequence
//ff:what TestNearOfDate — a word that is a date holding its last full stop is read by the rules of a sentence as a word that ends in the full stop: the name of its last part is the full stop's; the same date with a particle after it ends in the particle, and a date with no full stop has no last name
package parse

import (
	"testing"

	"github.com/geul-org/nlgeul/pkg/rule"
)

func TestNearOfDate(t *testing.T) {
	word := func(parts ...Part) Branch { return Branch{Words: []Eojeol{{Parts: parts}}} }
	date := Part{Text: "2005.3.1.", Name: nameOf(dateName), Stem: true}
	if got := nearOf(word(date)); got != (rule.Near{Stem: "2005.3.1.", Kind: dateName, Last: stopName}) {
		t.Fatal(got)
	}
	from := Part{Text: "부터", Name: Name{Kind: "보조사", Form: "부터"}}
	if got := nearOf(word(date, from)); got.Last != "보조사:부터" || got.Stem != "2005.3.1." {
		t.Fatal("a particle after it", got)
	}
	if got := nearOf(word(Part{Text: "2005.3.1", Name: nameOf(dateName), Stem: true})); got.Last != "" || got.Stem != "2005.3.1" {
		t.Fatal("no full stop", got)
	}
}
