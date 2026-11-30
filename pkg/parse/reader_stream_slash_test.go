//ff:func feature=parse type=reader control=iteration dimension=1
//ff:what TestReaderStreamSlash — with no word table, two runs of Latin letters joined by one slash are sent as one stretch of two readings: the path first (the one node, by lambda), and the way Again gives next reads the slash as the sign between two words (the first run, /[:기호:빗금], the second run with its particle); a number over a number or over letters, a path of two slashes and a file's name are read as before (one reading)
package parse

import (
	"strings"
	"testing"
)

func TestReaderStreamSlash(t *testing.T) {
	r, err := New(Options{})
	if err != nil {
		t.Fatal(err)
	}
	st := r.Stream("VR/AR을 본다")
	seg, ok := st.Next()
	if !ok || seg.Region != (Span{0, 6}) || firstLine(seg) != "VR/AR[:열:URI]+을[ko:목적격:을]" || seg.Ways.Int64() < 2 {
		t.Fatal(firstLine(seg))
	}
	if got := streamText(r, "VR/AR을 본다"); !strings.Contains(got, "\nVR[:열:영숫자] /[:기호:빗금] AR[:열:영숫자]+을[ko:목적격:을]\n") {
		t.Fatal("no way reads the slash as a sign between two words\n" + got)
	}
	for _, text := range []string{"1/3", "a/b/c", "a/b.txt", "120/73zz"} {
		if got := streamText(r, text); strings.Contains(got, " /[:기호:빗금] ") {
			t.Errorf("%q: read as two words and a slash\n%s", text, got)
		}
	}
}
