//ff:func feature=parse type=helper control=sequence
//ff:what TestFrameFact — an opening candidate of a sign read only at the two ends of a word stands on the first letter of such a word, a closing one on the last
package parse

import (
	"testing"

	"github.com/geul-org/nlgeul/pkg/rule"
)

func TestFrameFact(t *testing.T) {
	if got := frameFact(openName); got != rule.MarkFrameOpen {
		t.Errorf("opening: %b", got)
	}
	if got := frameFact(shutName); got != rule.MarkFrameShut {
		t.Errorf("closing: %b", got)
	}
}
