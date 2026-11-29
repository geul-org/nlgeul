//ff:func feature=parse type=reader control=iteration dimension=1
//ff:what TestHeadSlash — a unit that begins with a slash and Hangul right after it has the slash read as a word of its own too (sc.mid at the first place: 기호:빗금), with the path's atom kept; a unit that begins with no atom, with a longer path, with a slash alone or with another atom has no such sign
package parse

import "testing"

func TestHeadSlash(t *testing.T) {
	for _, text := range []string{"/왼쪽", "/에"} {
		sc := scanOf(text)
		m, ok := sc.mid[0]
		if !ok || len(m.candidates) != 1 || m.candidates[0].Text != "/" || m.candidates[0].Name != nameOf(slashName) {
			t.Fatalf("%q: %v", text, sc.mid)
		}
		if a := sc.atoms[0]; a.end != 1 || atomNames(a) != pathName {
			t.Fatalf("%q: the path stays: %v", text, sc.atoms)
		}
	}
	for _, text := range []string{"왼쪽", "/usr/bin", "/ab", "/", "3월", "ab가", "/왼쪽/오른쪽"} {
		if sc := scanOf(text); len(sc.mid) != 0 {
			t.Errorf("%q: %v", text, sc.mid)
		}
	}
}
