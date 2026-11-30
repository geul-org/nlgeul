//ff:func feature=parse type=reader control=sequence
//ff:what TestLoadSystems — the table of systems held in the program is read (every kind and form of it and the open kinds), and a table with a system not of SystemNames or a row written twice is an error
package parse

import (
	"testing"

	"github.com/geul-org/nlgeul/pkg/data"
)

func TestLoadSystems(t *testing.T) {
	s, err := loadSystems(data.Must(data.Rows("systems", 3)))
	if err != nil || len(s.pairs) < 1000 || s.open["열기"] != "" || s.open["사건"] != "ko" || s.open["제목"] != "md" || s.pairs[Name{"열쇠", "체언"}] != "ko" {
		t.Fatal(err, len(s.pairs), s.open)
	}
	names := []string{"체계", "갈래", "무엇"}
	if _, err := loadSystems([]data.Row{{File: "x", Line: 2, Names: names, Cells: []string{"fr", "주격", "가"}}}); err == nil {
		t.Fatal("a system not of the set")
	}
	twice := []data.Row{{File: "x", Line: 2, Names: names, Cells: []string{"ko", "주격", "가"}}, {File: "x", Line: 3, Names: names, Cells: []string{"-", "주격", "가"}}}
	if _, err := loadSystems(twice); err == nil {
		t.Fatal("a kind and form twice")
	}
}
