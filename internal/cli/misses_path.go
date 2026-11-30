//ff:func feature=cli type=helper control=sequence
//ff:what missesPath — the misses table a command reads: the path given (--misses), else the environment variable NLGEUL_MISSES, else misses.tsv in the folder of the word table when a word table is given and that file is there, else none (no form is read as written wrong)
package cli

import (
	"os"
	"path/filepath"
)

// A path given (by the flag or the variable) that cannot be read is the
// reader's error, as a word table's is; the file beside the word table
// is read only when it is there.
func missesPath(misses, words string) string {
	if misses != "" {
		return misses
	}
	if env := os.Getenv("NLGEUL_MISSES"); env != "" {
		return env
	}
	if words == "" {
		return ""
	}
	beside := filepath.Join(filepath.Dir(words), "misses.tsv")
	if _, err := os.Stat(beside); err != nil {
		return ""
	}
	return beside
}
