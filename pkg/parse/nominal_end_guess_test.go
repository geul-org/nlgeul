//ff:func feature=parse type=helper control=sequence
//ff:what TestNominalEndGuess — a word that ends in a unit guessed by its shape after a number ends in a nominal, as one that ends in a unit of the table does; a last piece of the kind 추정 that is no unit does not
package parse

import "testing"

func TestNominalEndGuess(t *testing.T) {
	number := Part{Text: "7", Name: Name{"수", "십진"}, Stem: true}
	if !nominalEnd([]Part{number, {Text: "zz", Name: Name{"추정", "단위"}}}) {
		t.Fatal("a guessed unit after a number")
	}
	if nominalEnd([]Part{number, {Text: "zz", Name: Name{"추정", "다른 것"}}}) {
		t.Fatal("only the guessed unit")
	}
}
