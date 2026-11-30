//ff:func feature=parse type=reader control=iteration dimension=1
//ff:what TestPrefixOf — a line of the table of prefixes is read into its form, what it takes after it and whether it takes a predicate's stem of one syllable (용언만); a prefix of numbers has - in its third column and takes no short stem; the table held in the program has 개 as a prefix of words that takes a short predicate's stem, 비 as one that does not, and 갑 and 을 as prefixes of numbers; a form that is not whole Hangul syllables or is empty, a name outside the set of a column, and a prefix of numbers with its third column written are errors that name the column
package parse

import "testing"

func TestPrefixOf(t *testing.T) {
	p, err := prefixOf(rowFor("개", "낱말", "용언만"))
	if err != nil || p != (prefix{form: "개", takes: prefixWord, short: true}) {
		t.Fatal(p, err)
	}
	p, err = prefixOf(rowFor("비", "낱말", "받지 않음"))
	if err != nil || p != (prefix{form: "비", takes: prefixWord}) {
		t.Fatal(p, err)
	}
	p, err = prefixOf(rowFor("갑", "수", "-"))
	if err != nil || p != (prefix{form: "갑", takes: prefixNumber}) {
		t.Fatal(p, err)
	}
	held := map[string]prefix{}
	for _, p := range prefixes {
		held[p.form] = p
	}
	if len(held) != len(prefixes) || !held["개"].short || held["개"].takes != prefixWord || held["비"].short || held["비"].takes != prefixWord || held["갑"].takes != prefixNumber || held["을"].takes != prefixNumber {
		t.Fatal("the table held in the program", prefixes)
	}
	for _, c := range []struct {
		row   []string
		parts []string
	}{
		{[]string{"a", "낱말", "용언만"}, []string{"1번째 칸(꼴)", "한글 음절"}},
		{[]string{"ㄴ개", "낱말", "용언만"}, []string{"1번째 칸(꼴)", "한글 음절로만"}},
		{[]string{"", "낱말", "용언만"}, []string{"1번째 칸(꼴)", "한글 음절로만"}},
		{[]string{"개", "용언", "용언만"}, []string{"2번째 칸", "쓸 수 있는 이름", "낱말"}},
		{[]string{"개", "낱말", "-"}, []string{"3번째 칸", "쓸 수 있는 이름", "받지 않음"}},
		{[]string{"갑", "수", "용언만"}, []string{"3번째 칸", "-를 적는다"}},
	} {
		_, err := prefixOf(rowFor(c.row...))
		errHas(t, err, c.parts...)
	}
}
