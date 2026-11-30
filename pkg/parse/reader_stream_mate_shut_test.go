//ff:func feature=parse type=reader control=iteration dimension=1
//ff:what TestReaderStreamMateShut — with no word table, a quotation opened with one shape of a mark and closed with another is read as a pair: the closing mark closes at the depth of the opening one, before its reading as a closing with none of its kind open (“…"라고, '…’가, "…”고); a double prime and a prime are read as quotation marks too (″ opens beside its letter and a round mark closes it, ′ closes a single mark read as opening), and right after a digit they stay the number's unit of measure; a straight mark right after a digit inside a round quotation stays a unit first, its closing of the round mark lowered behind (“… 3" …”); an opening mark with one of its kind open is read inside it first and in its place second (“ … ”곰 … 다“고: 열기:2 then 열기:1, 닫기:2 then 닫기:1)
package parse

import (
	"strings"
	"testing"
)

func TestReaderStreamMateShut(t *testing.T) {
	r, err := New(Options{})
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		in   string
		want []string
	}{
		{"그는 “집에 가겠다\"라고 했다.", []string{"“[:열기:1]", "가겠다", "\"[:닫기:1]\t성립 1.00", "\"[:닫기:0]\t성립 1.00", "\"[:열기:2]\t성립 0.33", "+라고[ko:맺음:라고]"}},
		{"오늘 '봄 잔치’가 열린다.", []string{"'[:열기:1]", "잔치", "’[:닫기:1]\t성립 1.00", "’[:닫기:0]", "+가[ko:주격:가]"}},
		{"그는 \"좋다”고 했다.", []string{"\"[:열기:1]", "좋다", "”[:닫기:1]", "”[:닫기:0]", "+고[ko:맺음:고]"}},
		{"그는 “길이는 3\" 정도다”라고 했다.", []string{"“[:열기:1]", "\"[ko:단위:인치]\t성립 1.00", "\"[:닫기:1]\t성립 0.33", "정도다", "”[:닫기:1]\t성립 1.00"}},
		{"″일부 곰이 왔다.”", []string{"″[:열기:1]\t성립 1.00", "″\t성립 1.00", "왔다", ".[:기호:마침표]", "”[:닫기:1]"}},
		{"그는 ’봄 들어 처음으로′ 왔다.", []string{"’[:열기:1]", "처음으로", "′[:닫기:1]\t성립 1.00", "′\t성립 1.00", "′[:열기:2]\t성립 0.33", "왔다"}},
		{"그는 “두 곰이 왔다며 ”두 곰 모두 좋겠다“고 했다.", []string{"“[:열기:1]", "”[:열기:2]\t성립 1.00", "”[:열기:1]\t성립 1.00", "좋겠다", "“[:닫기:2]\t성립 1.00", "“[:닫기:1]\t성립 1.00", "+고[ko:맺음:고]"}},
	} {
		lines := scoredLines(r, c.in)
		if miss := missingLine(lines, c.want); miss != "" {
			t.Errorf("%q: no line starts with %q in order, in\n%s", c.in, miss, strings.Join(lines, "\n"))
		}
	}
	for _, in := range []string{"길이는 3″ 이다.", "키는 5′ 이다."} {
		if text := strings.Join(scoredLines(r, in), "\n"); strings.Contains(text, "열기") || strings.Contains(text, "닫기") || !strings.Contains(text, ":단위:") {
			t.Errorf("%q: a prime right after a digit is read as a sign of a pair, in\n%s", in, text)
		}
	}
}
