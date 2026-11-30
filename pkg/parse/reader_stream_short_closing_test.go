//ff:func feature=parse type=reader control=iteration dimension=1
//ff:what TestReaderStreamShortClosing — end to end with the small table of testdata: the shortened closings 달까, ㄴ달까, 는달까 and 랄까 are read after the stems they follow (좋달까, 간달까, 먹는달까, 학생이랄까), and with no word table no candidate holds their names
package parse

import (
	"strings"
	"testing"
)

func TestReaderStreamShortClosing(t *testing.T) {
	with, err := New(Options{Words: "testdata/words-short.tsv"})
	if err != nil {
		t.Fatal(err)
	}
	without, err := New(Options{})
	if err != nil {
		t.Fatal(err)
	}
	cases := []struct{ sentence, want, name string }{
		{"좋달까", "좋[ko:열쇠:형용사]+달까[ko:맺음:달까(다고 할까)]", "맺음:달까(다고 할까)"},
		{"간달까", "가[ko:열쇠:동사]+(ㄴ)달까[ko:맺음:ㄴ달까(ㄴ다고 할까)]", "맺음:ㄴ달까(ㄴ다고 할까)"},
		{"먹는달까", "먹[ko:열쇠:동사]+는달까[ko:맺음:는달까(는다고 할까)]", "맺음:는달까(는다고 할까)"},
		{"학생이랄까", "학생[ko:열쇠:체언]+이[ko:서술격:이]+랄까[ko:맺음:랄까(라고 할까)]", "맺음:랄까(라고 할까)"},
	}
	for _, c := range cases {
		got := streamText(with, c.sentence)
		if !strings.Contains(got, "\n"+c.want+"\n") {
			t.Errorf("%s: missing %q in\n%s", c.sentence, c.want, got)
		}
		if bare := streamText(without, c.sentence); strings.Contains(bare, c.name) {
			t.Errorf("%s: %q read with no word table:\n%s", c.sentence, c.name, bare)
		}
	}
}
