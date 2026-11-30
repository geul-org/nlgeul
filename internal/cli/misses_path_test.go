//ff:func feature=cli type=helper control=sequence
//ff:what TestMissesPath — the path given comes first, then NLGEUL_MISSES, then misses.tsv in the word table's folder when it is there; none with no word table or no such file
package cli

import (
	"os"
	"path/filepath"
	"testing"
)

func TestMissesPath(t *testing.T) {
	dir := t.TempDir()
	words, beside := filepath.Join(dir, "words.tsv"), filepath.Join(dir, "misses.tsv")
	t.Setenv("NLGEUL_MISSES", "")
	if got := missesPath("", words); got != "" {
		t.Fatal("no file beside the word table", got)
	}
	if err := os.WriteFile(beside, []byte("# 칸(탭으로 나눔): 틀린 꼴, 바른 해석\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if got := missesPath("", words); got != beside {
		t.Fatal("the file beside the word table", got)
	}
	if got := missesPath("", ""); got != "" {
		t.Fatal("no word table", got)
	}
	if got := missesPath("given.tsv", words); got != "given.tsv" {
		t.Fatal("the path given", got)
	}
	t.Setenv("NLGEUL_MISSES", "env.tsv")
	if got := missesPath("", words); got != "env.tsv" {
		t.Fatal("the variable before the file beside", got)
	}
	if got := missesPath("given.tsv", ""); got != "given.tsv" {
		t.Fatal("the path given before the variable", got)
	}
}
