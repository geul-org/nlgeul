//ff:func feature=parse type=reader control=iteration dimension=1
//ff:what TestParseWord — a line gives its key, kind, irregular type and count; a verb and an adjective are told apart; an interjection, a preposition and a conjunction each have their own kind, and an unlisted part of speech is folded as the interjections are; a line with other than four columns (a fifth column of a right form too: the misses table holds a word written wrong), no key or a bad count is refused
package parse

import (
	"strings"
	"testing"
)

func TestParseWord(t *testing.T) {
	if key, kind, irr, count, err := parseWord("마시\t동사\t규칙\t900"); err != nil || key != "마시" || kind != kindVerb || irr != 0 || count != 900 {
		t.Fatal(key, kind, irr, count, err)
	}
	if _, kind, irr, _, _ := parseWord("덥\t형용사\tㅂ\t7"); kind != kindAdj || irr != irrB {
		t.Fatal(kind, irr)
	}
	if _, kind, _, _, err := parseWord("of\t전치사\t\t3"); err != nil || kind != kindPreposition {
		t.Fatal(kind, err)
	}
	for part, want := range map[string]int{"감탄사": kindInterjection, "접속사": kindConjunction, "의존명사": kindInterjection} {
		if _, kind, _, _, err := parseWord("흠\t" + part + "\t\t3"); err != nil || kind != want {
			t.Fatal(part, kind, err)
		}
	}
	for _, bad := range []string{"마시\t동사\t900", "맞기\t동사\t규칙\t0\t맡기", "마시\t동사\t규칙\t900\t", "\t동사\t규칙\t900", "마시\t동사\t규칙\t많이", "마시\t동사\t규칙\t-1"} {
		if _, _, _, _, err := parseWord(bad); err == nil {
			t.Errorf("%q accepted", bad)
		}
	}
	if _, _, _, _, err := parseWord("맞기\t동사\t규칙\t0\t맡기"); err == nil || !strings.Contains(err.Error(), "칸 넷") || !strings.Contains(err.Error(), "오표기 표") {
		t.Fatal(err)
	}
}
