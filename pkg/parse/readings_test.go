//ff:func feature=parse type=helper control=iteration dimension=1
//ff:what TestReadings — the candidates one graph that stood gives in one way: a closing of a mark of another shape reads as deep as that mark and closes it with what was opened after it; a closing reads as deep as the nearest sign of its kind; a closing with none of its kind open reads at loneDepth's depth and leaves the way as it was; an opening reads one deeper than what stands open, and an opening quotation mark with one of its kind open reads at that mark's depth too, in its place; an opening bracket with one of its kind open reads once
package parse

import (
	"reflect"
	"testing"

	"github.com/geul-org/nlgeul/pkg/rule"
)

func TestReadings(t *testing.T) {
	onto := rule.Mark{Left: rule.SideHangul, Right: rule.SideHangul}
	for _, c := range []struct {
		e        *entry
		sign     rune
		way      string
		at, mate int
		want     []pairing
		after    []string
	}{
		{&entry{form: shutName, mate: true}, '"', "(“[", -1, 1, []pairing{{shutName, 2, 1}}, []string{"("}},
		{&entry{form: shutName}, '”', "(“[", 1, -1, []pairing{{shutName, 2, 1}}, []string{"("}},
		{&entry{form: shutName}, '”', "(", -1, -1, []pairing{{shutName, 0, 1}}, []string{"("}},
		{&entry{form: shutName}, ')', "“", -1, -1, []pairing{{shutName, loneBracketDepth, 1}}, []string{"“"}},
		{&entry{form: openName}, '“', "(“[", 1, -1, []pairing{{openName, 4, 1}, {openName, 2, 1}}, []string{"(“[“", "(“"}},
		{&entry{form: openName}, '”', "“", 0, -1, []pairing{{openName, 2, 1}, {openName, 1, 1}}, []string{"““", "“"}},
		{&entry{form: openName}, '“', "(", -1, -1, []pairing{{openName, 2, 1}}, []string{"(“"}},
		{&entry{form: openName}, '(', "(", 0, -1, []pairing{{openName, 2, 1}}, []string{"(("}},
		{&entry{form: openName}, '(', "", -1, -1, []pairing{{openName, 1, 1}}, []string{"("}},
	} {
		got, after := readings(c.e, c.sign, pairRows[c.sign], onto, []rune(c.way), c.at, c.mate, 1)
		if !reflect.DeepEqual(got, c.want) || !reflect.DeepEqual(after, c.after) {
			t.Errorf("%c %s with %q open: %v after %q, want %v after %q", c.sign, c.e.form, c.way, got, after, c.want, c.after)
		}
	}
}
