//ff:func feature=parse type=reader control=iteration dimension=1
//ff:what TestMissOf — a line of one piece that is a stem or a closing is read and put in (Read, no why); a reading of two pieces is not put in (Read false, two pieces, why), nor one of another kind; a line the reader stops at is an error with nothing else; every line of the misses table of this repository (missesFile) is one piece and put in
package parse

import (
	"testing"

	"github.com/geul-org/nlgeul/pkg/data"
)

func TestMissOf(t *testing.T) {
	for wrong, reading := range map[string]string{"꺼": "거[ko:의존명사:거,오타정정:꺼]", "해모글로빈": "헤모글로빈[ko:열쇠:체언,오타정정:해모글로빈]", "께": "(ㄹ)게[ko:맺음:ㄹ게,오타정정:께]"} {
		if m, err := MissOf(wrong, reading); err != nil || m != (Miss{Pieces: 1, Read: true}) {
			t.Errorf("%s: %+v %v", wrong, m, err)
		}
	}
	if m, err := MissOf("갈께", "가[ko:열쇠:동사]+(ㄹ)게[ko:맺음:ㄹ게,오타정정:ㄹ께]"); err != nil || m.Pieces != 2 || m.Read || m.Why == "" {
		t.Fatal("a reading of two pieces", m, err)
	}
	if m, err := MissOf("에", "의[ko:관형격:의,오타정정:에]"); err != nil || m.Pieces != 1 || m.Read || m.Why == "" {
		t.Fatal("a piece of another kind", m, err)
	}
	m, err := MissOf("께", "게[ko:맺음:ㄹ게,오타정정:께]")
	if m != (Miss{}) {
		t.Fatal(m)
	}
	errHas(t, err, "(ㄹ)게로 찍는다")
	rows, err := data.FileRows(missesFile, 2)
	if err != nil || len(rows) != 134 {
		t.Fatal(len(rows), err)
	}
	for _, row := range rows {
		if m, err := MissOf(row.Cells[0], row.Cells[1]); err != nil || m != (Miss{Pieces: 1, Read: true}) {
			t.Errorf("%s: %+v %v", row.Cells[0], m, err)
		}
	}
}
