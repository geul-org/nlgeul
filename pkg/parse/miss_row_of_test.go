//ff:func feature=parse type=reader control=sequence
//ff:what TestMissRowOf — a row is read as missLineOf reads its two cells; an error names the file, the line, the reading's column and its cell, then says what is wrong (a written form begun with # too); the misses table of this repository (missesFile) is 134 rows, as many as loadMisses reads, its first and last read alike
package parse

import (
	"testing"

	"github.com/geul-org/nlgeul/pkg/data"
)

func TestMissRowOf(t *testing.T) {
	row := data.Row{File: "misses.tsv", Line: 3, Names: []string{"틀린 꼴", "바른 해석"}, Cells: []string{"꺼", "거[ko:의존명사:거,오타정정:꺼]"}}
	if m, err := missRowOf(row); err != nil || m != (missLine{wrong: "꺼", pieces: 1, stem: true, right: "거", kind: kindNominal}) {
		t.Fatal(m, err)
	}
	row.Cells = []string{"꺼", "거[ko:의존명사:거]"}
	m, err := missRowOf(row)
	if m != (missLine{}) {
		t.Fatal(m)
	}
	errHas(t, err, `표 misses.tsv 3번째 줄 2번째 칸(바른 해석) "거[ko:의존명사:거]"`, "오타정정:꺼")
	row.Cells = []string{"#꺼", "거[ko:의존명사:거,오타정정:#꺼]"}
	_, err = missRowOf(row)
	errHas(t, err, "3번째 줄", "틀린 꼴은")
	rows, err := data.FileRows(missesFile, 2)
	held, herr := loadMisses(missesFile)
	if err != nil || herr != nil || len(rows) != 134 || len(held) != len(rows) {
		t.Fatal(len(rows), len(held), err, herr)
	}
	first, ferr := missRowOf(rows[0])
	last, lerr := missRowOf(rows[133])
	if ferr != nil || lerr != nil || first != held[0] || last != held[133] {
		t.Fatal(first, last, ferr, lerr)
	}
}
