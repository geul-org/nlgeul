//ff:func feature=parse type=reader control=sequence
//ff:what TestSystemSetAdd — a row of a kind and form puts its system in (- is no system), a form in parentheses puts it in for the kind alone; a kind and form written twice and an open kind written twice are errors that name the line
package parse

import (
	"strings"
	"testing"

	"github.com/geul-org/nlgeul/pkg/data"
)

func TestSystemSetAdd(t *testing.T) {
	s := systemSet{pairs: map[Name]string{}, open: map[string]string{}}
	row := func(line int, cells ...string) data.Row {
		return data.Row{File: "systems.tsv", Line: line, Names: []string{"체계", "갈래", "무엇"}, Cells: cells}
	}
	if err := s.add(row(2, "ko", "주격", "가")); err != nil || s.pairs[Name{"주격", "가"}] != "ko" {
		t.Fatal(err, s)
	}
	if err := s.add(row(3, "-", "기호", "마침표")); err != nil || s.pairs[Name{"기호", "마침표"}] != "" {
		t.Fatal(err, s)
	}
	if err := s.add(row(4, "md", "제목", "(# 개수 1 이상)")); err != nil || s.open["제목"] != "md" || len(s.pairs) != 2 {
		t.Fatal(err, s)
	}
	if err := s.add(row(5, "en", "주격", "가")); err == nil || !strings.Contains(err.Error(), "5번째 줄") {
		t.Fatal("a kind and form twice", err)
	}
	if err := s.add(row(6, "-", "제목", "(아무 글)")); err == nil || !strings.Contains(err.Error(), "6번째 줄") {
		t.Fatal("an open kind twice", err)
	}
}
