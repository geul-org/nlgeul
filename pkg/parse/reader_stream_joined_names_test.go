//ff:func feature=parse type=reader control=iteration dimension=1
//ff:what TestReaderStreamJoinedNames — with no word table, what a number or a run of Latin letters and digits joined by a sign is called: money by its sign (돈:달러, 돈:원), a sign at a number's front by the sign (부호:음, 부호:양), a telephone number, an IP address, a mail address, an address and an option under the kind 열, a ratio and a time under the kind 수; a number with a thousands separator and a point is read once, 수:십진
package parse

import (
	"strings"
	"testing"
)

func TestReaderStreamJoinedNames(t *testing.T) {
	r, err := New(Options{})
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		in   string
		want []string
	}{
		{"$5 다", []string{"$5[:돈:달러]", "$5[:수:십진]"}},
		{"₩500 다", []string{"₩500[:돈:원]", "₩500[:수:십진]"}},
		{"-3 이다", []string{"-3[:부호:음]", "-3[:수:십진]"}},
		{"+3 이다", []string{"+3[:부호:양]", "+3[:수:십진]"}},
		{"02-123-4567 이다", []string{"02-123-4567[:열:전화]"}},
		{"192.168.0.1 이다", []string{"192.168.0.1[:열:IP]", "192.168.0.1[:열:버전]"}},
		{"a@b.com 이다", []string{"a@b.com[:열:전자우편]"}},
		{"https://a.b/c 다", []string{"https://a.b/c[:열:URI]"}},
		{"--help 다", []string{"--help[:열:옵션]"}},
		{"3:2 다", []string{"3:2[:수:비율]"}},
		{"10:30 다", []string{"10:30[:수:시각]", "10:30[:수:비율]"}},
		{"3~5 다", []string{"3~5[:수:범위]"}},
		{"3.5 다", []string{"3.5[:수:십진]", "3.5[:열:버전]", "3.5[:수:날짜]"}},
		{"1,000.5 다", []string{"1,000.5[:수:십진]", "1,000.5[:열:버전]"}},
	} {
		lines := scoredLines(r, c.in)
		if miss := missingLine(lines, c.want); miss != "" {
			t.Errorf("%q: no line starts with %q in order, in\n%s", c.in, miss, strings.Join(lines, "\n"))
		}
	}
	once := 0
	for _, line := range scoredLines(r, "1,000.5 다") {
		if strings.HasPrefix(line, "1,000.5[:수:십진]\t") {
			once++
		}
	}
	if once != 1 {
		t.Fatalf("1,000.5 is read as 수:십진 %d times", once)
	}
}
