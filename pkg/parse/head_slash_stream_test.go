//ff:func feature=parse type=reader control=iteration dimension=1
//ff:what TestHeadSlashStream — a slash written right before a word is sent up as the sign 빗금 and the word after it first (/[:기호:빗금] 가방), also right after a closing bracket; a slash with a marker alone after it keeps the reading of a path with that marker first (/[:열:URI]+가) and has the sign beside it in another way of cutting
package parse

import (
	"strings"
	"testing"
)

func TestHeadSlashStream(t *testing.T) {
	r := streamReader(t, "words-stream.tsv")
	for text, first := range map[string]string{"/가방": "/[:기호:빗금] 가방[ko:열쇠:체언]", "/가": "/[:열:URI]+가[ko:주격:가]"} {
		if lines := streamLines(r, text); len(lines) == 0 || lines[0] != first {
			t.Errorf("%q: first %q", text, lines)
		}
	}
	if all := "\n" + strings.Join(streamLines(r, "/가"), "\n"); !strings.Contains(all, "\n/[:기호:빗금] 가") {
		t.Fatal("the sign stands in another way", all)
	}
	if all := "\n" + strings.Join(streamLines(r, "(방)/가방"), "\n") + "\n"; !strings.Contains(all, "\n/[:기호:빗금] 가방[ko:열쇠:체언]\n") {
		t.Fatal("after a closing bracket", all)
	}
}
