//ff:func feature=parse type=helper control=sequence
//ff:what TestWrittenForms — the words and the forms the misses table writes them wrong in, in order and each once, and not the forms written for other words; with the table of this layer, 것, 거 and 꺼 (boundForms)
package parse

import (
	"slices"
	"testing"
)

func TestWrittenForms(t *testing.T) {
	ms := []stemMiss{{"꺼", "거", kindNominal}, {"갯수", "개수", kindNominal}, {"꺼", "것", kindNominal}}
	if got := writtenForms([]string{"것", "거"}, ms); !slices.Equal(got, []string{"거", "것", "꺼"}) {
		t.Fatal(got)
	}
	if got := writtenForms([]string{"거"}, nil); !slices.Equal(got, []string{"거"}) {
		t.Fatal(got)
	}
	if !slices.Equal(boundForms, []string{"거", "것", "꺼"}) {
		t.Fatal(boundForms)
	}
}
