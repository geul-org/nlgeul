//ff:func feature=data type=reader control=sequence
//ff:what TestFileRows — a table in a file is read by its path, with the path as the file on every row; a file that is not there is the error of reading it, and one written wrong is the error rowsOf gives, naming the path
package data

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestFileRows(t *testing.T) {
	dir := t.TempDir()
	ok, bad := filepath.Join(dir, "ok.tsv"), filepath.Join(dir, "bad.tsv")
	if err := os.WriteFile(ok, []byte(head+"꼴, 수\n# 주석\n가\t1\n\n나\t2\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(bad, []byte(head+"꼴, 수\n가\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	rows, err := FileRows(ok, 2)
	if err != nil || len(rows) != 2 || rows[0].File != ok || rows[0].Line != 3 || rows[1].Line != 5 || rows[1].Cells[0] != "나" {
		t.Fatal(rows, err)
	}
	if _, err := FileRows(filepath.Join(dir, "none.tsv"), 2); !errors.Is(err, fs.ErrNotExist) {
		t.Fatal(err)
	}
	if _, err := FileRows(bad, 2); err == nil || !strings.Contains(err.Error(), "표 "+bad+" 2번째 줄") {
		t.Fatal(err)
	}
}
