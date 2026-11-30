//ff:func feature=parse type=reader control=sequence
//ff:what TestAloneName — a run of a name bound by hyphens is named as it is read alone: digits as the number, a word of the word table by its first kind, another run as a run of Latin letters and digits no table lists
package parse

import (
	"testing"

	"github.com/geul-org/nlgeul/pkg/rule"
)

func TestAloneName(t *testing.T) {
	ix := wordsScan("x", layerCost).ix
	if got := ix.aloneName("35"); got != sideNumberName("35") {
		t.Fatal(got)
	}
	known := ix.knownCandidates("foo", rule.TailBare, true, false, false, false, false, false)
	if got := ix.aloneName("foo"); len(known) == 0 || got != partName(known[0].name, "foo") || got == nameOf(runName) {
		t.Fatal("a word of the word table", got)
	}
	if got := ix.aloneName("Zxq"); got != nameOf(runName) {
		t.Fatal("a run no table lists", got)
	}
}
