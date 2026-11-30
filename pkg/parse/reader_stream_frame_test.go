//ff:func feature=parse type=reader control=iteration dimension=1
//ff:what TestReaderStreamFrame — with no word table, a wall of a table at the two ends of a word opens and closes a pair beside its reading as a box-drawing sign (│[:열기:1], │[:닫기:1], each with │[:기호:상자 그림]), and a bracket inside is one deeper; a wall written apart, a word of three walls and a word with a letter after the last wall are read as before (the box-drawing sign alone, no opening or closing)
package parse

import (
	"strings"
	"testing"
)

func TestReaderStreamFrame(t *testing.T) {
	r, err := New(Options{})
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		in    string
		pairs int
		want  []string
	}{
		{"│반│", 2, []string{"│[:열기:1]\t성립 1.00", "│[:기호:상자 그림]\t성립 1.00", "│[:닫기:1]\t성립 1.00", "│[:기호:상자 그림]\t성립 1.00"}},
		{"표의 │(반)│ 칸", 2, []string{"│[:열기:1]", "│[:기호:상자 그림]", "([:열기:2]", ")[:닫기:2]", "│[:닫기:1]", "│[:기호:상자 그림]"}},
		{"│ 반 │ 값 │", 0, []string{"│[:기호:상자 그림]", "│[:기호:상자 그림]", "│[:기호:상자 그림]"}},
		{"│ 반", 0, []string{"│[:기호:상자 그림]"}},
		{"│", 0, []string{"│[:기호:상자 그림]"}},
		{"│반│값│", 0, []string{"│[:기호:상자 그림]"}},
		{"│반│을", 0, []string{"│[:기호:상자 그림]"}},
	} {
		lines := scoredLines(r, c.in)
		if miss := missingLine(lines, c.want); miss != "" {
			t.Errorf("%q: no line starts with %q in order, in\n%s", c.in, miss, strings.Join(lines, "\n"))
		}
		all := strings.Join(lines, "\n")
		if got := strings.Count(all, "│[:열기:") + strings.Count(all, "│[:닫기:"); got != c.pairs {
			t.Errorf("%q: %d walls read as a sign of a pair, want %d, in\n%s", c.in, got, c.pairs, all)
		}
	}
}
