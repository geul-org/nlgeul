//ff:func feature=parse type=reader control=sequence
//ff:what TestAddSpokenWords — with a word table every row of the table of closed-set words written as they are spoken is a key of the index: 그리구 has the name, the graph, the kind and what its set takes of 그리고, and its own letters as its form, and 그리고 stays as it is; without a word table there is no such key; a row whose standard word is no closed-set word makes none
package parse

import "testing"

func TestAddSpokenWords(t *testing.T) {
	bare, err := newIndex(Options{})
	if err != nil {
		t.Fatal(err)
	}
	if bare.words["그리구"] != nil || bare.closed["그리구"] != 0 {
		t.Fatal("no word table, no written forms", bare.words["그리구"])
	}
	ix, err := newIndex(Options{Words: "testdata/words.tsv"})
	if err != nil {
		t.Fatal(err)
	}
	standard, e := ix.words["그리고"], ix.words["그리구"]
	if e == nil || e == standard || e.name != "접속 부사:그리고" || e.form != "그리구" || e.g != standard.g || e.class != classKey {
		t.Fatal("the standard word's entry under the written form", e)
	}
	if standard.form != "그리고" || ix.closed["그리구"] != kindAdverb || ix.takes["그리구"] != ix.takes["그리고"] {
		t.Fatal("the kind and the tails of the standard word", standard, ix.closed["그리구"], ix.takes["그리구"])
	}
	old := spokenWords
	t.Cleanup(func() { spokenWords = old })
	spokenWords = map[string]string{"그러구": "없는낱말", "하지마는": "하지만"}
	one := &index{words: map[string]*entry{"하지만": standard}, closed: map[string]int{"하지만": kindAdverb}, takes: map[string]int{"하지만": 3}}
	one.addSpokenWords()
	if len(one.words) != 2 || one.words["하지마는"] == nil || one.words["그러구"] != nil || one.closed["하지마는"] != kindAdverb || one.takes["하지마는"] != 3 {
		t.Fatal("a row with a standard word of the index, and no other", one.words, one.closed, one.takes)
	}
}
