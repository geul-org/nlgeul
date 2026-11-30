//ff:func feature=parse type=reader control=iteration dimension=1
//ff:what TestLoadWords — the table of testdata is read with comment lines skipped and a key's candidates folded into one, every line's count in the total; a missing file and a bad line (one of five columns too) are errors that say which
package parse

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLoadWords(t *testing.T) {
	lex, total, err := loadWords("testdata/words.tsv")
	if err != nil || lex["작"].kinds != kindNominal|kindAdj || lex["작"].count != 7000 || lex["작"].by[2] != 7000 || lex["작"].by[0] != 400 || lex["고양이"].count != 1000 || total <= 7000 {
		t.Fatal(lex["작"], total, err)
	}
	if _, _, err := loadWords("testdata/none.tsv"); err == nil || !strings.Contains(err.Error(), "낱말 표를 열 수 없다") {
		t.Fatal(err)
	}
	dir := t.TempDir()
	ok := filepath.Join(dir, "ok.tsv")
	os.WriteFile(ok, []byte("# x\n\n맡기\t동사\t규칙\t5\n맡기\t명사\t\t2\n"), 0o600)
	if lex, total, err := loadWords(ok); err != nil || total != 7 || lex["맡기"].kinds != kindVerb|kindNominal || lex["맡기"].count != 5 || len(lex) != 1 {
		t.Fatal(lex, total, err)
	}
	for n, line := range []string{"고양이 명사\n", "맞기\t동사\t규칙\t0\t맡기\n"} {
		bad := filepath.Join(dir, "bad.tsv")
		os.WriteFile(bad, []byte("# x\n\n고양이\t명사\t\t10\n"+line), 0o600)
		if _, _, err := loadWords(bad); err == nil || !strings.Contains(err.Error(), "4번째 줄") {
			t.Fatal(n, err)
		}
	}
}
