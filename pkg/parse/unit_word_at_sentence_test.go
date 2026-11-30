//ff:func feature=parse type=reader control=iteration dimension=2
//ff:what TestUnitWordAtSentence — end to end over a small word table that has 년간, 월경, 일전 and 점차 as words: right after a number the number and its unit come first and the word written after the unit stands as a word of its own (5년 │ 간, 2일 │ 전, 16점 │ 차; 경 is a suffix of the table of suffixes too and comes first as that, written onto the unit: 6월+경[ko:접미:경]), where the number and the known word came first before; 19세기 (no word written after a unit) keeps the known word, and 년간 and 월경 with no number before them stay as they were; the known word right after the number stays a candidate
package parse

import (
	"strings"
	"testing"
)

func TestUnitWordAtSentence(t *testing.T) {
	r := streamReader(t, "words-unit-word.tsv")
	for _, c := range []struct{ in, want string }{
		{"그는 5년간 일했다.", "5[:수:십진]+년[ko:단위:년] │ 간[ko:의존명사:간]"},
		{"6월경 왔다.", "6[:수:십진]+월[ko:단위:월]+경[ko:접미:경]"},
		{"2일전까지 왔다.", "2[:수:십진]+일[ko:단위:일] │ 전[ko:열쇠:체언]+까지[ko:보조사:까지]"},
		{"16점차까지", "16[:수:십진]+점[ko:단위:점] │ 차[ko:열쇠:체언]+까지[ko:보조사:까지]"},
		{"19세기의 일", "19[:수:십진] │ 세기[ko:열쇠:체언]+의[ko:관형격:의]"},
		{"년간 계획", "년간[ko:열쇠:체언]"},
		{"월경 주기", "월경[ko:열쇠:체언]"},
	} {
		var words []string
		for _, b := range bestNodes(r, c.in) {
			words = append(words, b.String())
		}
		if got := " │ " + strings.Join(words, " │ ") + " │ "; !strings.Contains(got, " │ "+c.want+" │ ") {
			t.Errorf("%s: want %s first\n%s", c.in, c.want, got)
		}
	}
	if !netHas(r, "그는 5년간 일했다.", "년간[ko:열쇠:체언]") {
		t.Fatal("년간 right after 5 is gone")
	}
}
