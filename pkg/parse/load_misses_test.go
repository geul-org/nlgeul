//ff:func feature=parse type=reader control=sequence
//ff:what TestLoadMisses — no path is no table; the misses table of this repository (missesFile) is read line by line in its order as missRowOf reads each; a file that cannot be read, a file without the first line of the columns and a line this layer cannot read are errors that say they are the misses table's, naming the file and the line
package parse

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadMisses(t *testing.T) {
	if got, err := loadMisses(""); got != nil || err != nil {
		t.Fatal(got, err)
	}
	held, err := loadMisses(missesFile)
	if err != nil || len(held) != 134 {
		t.Fatal(len(held), err)
	}
	if first := held[0]; first.wrong != "ㄹ껄" || !first.closing || first.name != "맺음:ㄹ걸" {
		t.Fatal(first)
	}
	dir := t.TempDir()
	_, err = loadMisses(filepath.Join(dir, "none.tsv"))
	errHas(t, err, "오표기 표: ", "none.tsv")
	bad := filepath.Join(dir, "bad.tsv")
	if err := os.WriteFile(bad, []byte("# 칸(탭으로 나눔): 틀린 꼴, 바른 해석\n꺼\t거[ko:의존명사:거,오타정정:꺼]\n꺼\t거[ko:의존명사:거]\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	got, err := loadMisses(bad)
	if got != nil {
		t.Fatal(got)
	}
	errHas(t, err, "오표기 표: 표 "+bad+" 3번째 줄 2번째 칸(바른 해석)", "오타정정:꺼")
	headless := filepath.Join(dir, "headless.tsv")
	if err := os.WriteFile(headless, []byte("꺼\t거[ko:의존명사:거,오타정정:꺼]\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	_, err = loadMisses(headless)
	errHas(t, err, "오표기 표: 표 "+headless+" 1번째 줄")
}
