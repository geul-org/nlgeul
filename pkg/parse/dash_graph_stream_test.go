//ff:func feature=parse type=rule control=iteration dimension=1
//ff:what TestDashGraphStream — end to end, with no word table: a row of hyphens or box-drawing lines written for a dash is 줄표 alone, at a word's edge and between letters (the letters around it are read as words, and the reading that keeps the row in a word stays); one hyphen alone is 줄표 and then 빼기, and 빼기 and then 줄표 between two numbers and inside a bracket; a rule across the page, a table's line, a frame, an arrow, a list's mark, an option, the minus cut between two amounts and one hyphen between letters that are not both Hangul are not read as a dash; one hyphen between two Hangul syllables is also read as a dash, beside the readings that keep it in a word
package parse

import (
	"slices"
	"strings"
	"testing"
)

func TestDashGraphStream(t *testing.T) {
	r, err := New(Options{})
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		in   string
		want []string
	}{
		{"그는 ─ 말했다", []string{"그[ko:대명사:그]+는[ko:보조사:는]", "─[:기호:줄표]", "말했[ko:추정:용언]+다[ko:맺음:다]"}},
		{"갔다 ── 그리고", []string{"갔[ko:추정:용언]+다[ko:맺음:다]", "──[:기호:줄표]", "그리고[ko:접속 부사:그리고]"}},
		{"갔다 --- 그리고", []string{"갔[ko:추정:용언]+다[ko:맺음:다]", "---[:기호:줄표]", "그리고[ko:접속 부사:그리고]"}},
		{"갔다 -- 그리고", []string{"갔[ko:추정:용언]+다[ko:맺음:다]", "--[:기호:줄표]", "그리고[ko:접속 부사:그리고]"}},
		{"갔다--그리고", []string{"갔[ko:추정:용언]+다[ko:맺음:다] --[:기호:줄표] 그리고[ko:접속 부사:그리고]", "갔다--그리고[ko:추정:체언]"}},
		{"답이다──누구", []string{"답[ko:추정:체언]+이[ko:서술격:이]+다[ko:맺음:다] ──[:기호:줄표] 누구[ko:추정:체언]"}},
		{"갔다 ---그리고", []string{"갔[ko:추정:용언]+다[ko:맺음:다]", "---[:기호:줄표]", "그리고[ko:접속 부사:그리고]"}},
		{"갔다---.", []string{"갔[ko:추정:용언]+다[ko:맺음:다]", "---[:기호:줄표]", ".[:기호:마침표]"}},
		{"보아.---그리고", []string{"보[ko:보조 용언:보]+아[ko:맺음:아]+.[:기호:마침표] ---[:기호:줄표] 그리고[ko:접속 부사:그리고]"}},
		{"-- 그는", []string{"--[:기호:줄표]", "그[ko:대명사:그]+는[ko:보조사:는]"}},
		{"이름 ----- 값", []string{"이름[ko:추정:체언]", "-----[:기호:줄표]", "값[ko:추정:체언]"}},
		{"서울 - 부산", []string{"서울[ko:추정:체언]", "-[:기호:줄표]", "-[:기호:빼기]", "부산[ko:추정:체언]"}},
		{"100 - 20", []string{"100[:수:십진]", "-[:기호:빼기]", "-[:기호:줄표]", "20[:수:십진]"}},
		{"3,000원 - 1,000원", []string{"3,000[:수:십진]+원[ko:단위:원]", "-[:기호:빼기]", "-[:기호:줄표]", "1,000[:수:십진]+원[ko:단위:원]"}},
		{"가 × [나 - 다]", []string{"[[:열기:1]", "-[:기호:빼기]", "-[:기호:줄표]", "][:닫기:1]"}},
		{"그는-나는", []string{"그[ko:대명사:그]+는[ko:보조사:는] -[:기호:줄표] 나[ko:추정:체언]+는[ko:보조사:는]", "그는-나는[ko:추정:체언]"}},
	} {
		if lines := streamLines(r, c.in); !linesInOrder(lines, c.want) {
			t.Errorf("%q: %q, want in this order %q", c.in, lines, c.want)
		}
	}
	for _, in := range []string{"---", "제목\n---\n글", "|---|---|", "| 이름 | 값 |\n|---|---|", "-----------", "+-----+-----+", "---- ----", "├────┼──────┤", "┌─┐", "a --> b", "a -> b", "- 항목 하나", "--head 를 준다", "-x 를 준다", "3,000원-1,000원", "가-x", "-고 를 붙인다", "10-20"} {
		named := func(line string) bool {
			return strings.Contains(line, "[:기호:줄표]") || strings.Contains(line, "-["+minusName+"]")
		}
		if lines := streamLines(r, in); slices.ContainsFunc(lines, named) {
			t.Errorf("%q: read as a dash or a minus: %q", in, lines)
		}
	}
}
