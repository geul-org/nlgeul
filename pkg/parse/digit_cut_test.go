//ff:func feature=parse type=reader control=iteration dimension=1
//ff:what TestDigitCut — a run of Latin letters and then digits is cut where its digits begin when a unit of the unit table written in Hangul stands right after it (box12개 at 3); not a run of digits alone, of letters alone, with digits before the letters, with another letter that is no Latin letter, with no unit after it, or with a unit written in Latin letters after it
package parse

import "testing"

func TestDigitCut(t *testing.T) {
	for _, c := range []struct {
		text string
		end  int
		cut  int
		ok   bool
	}{
		{"box12개", 5, 3, true},
		{"box12개월", 5, 3, true},
		{"ｂ7명", 2, 1, true},
		{"12개", 2, 0, false},
		{"box개", 3, 0, false},
		{"7box2개", 5, 0, false},
		{"a_1개", 3, 0, false},
		{"box12를", 5, 0, false},
		{"box12", 5, 0, false},
		{"box12 kg", 5, 0, false},
	} {
		s := []rune(c.text)
		cut, ok := digitCut(s, [2]int{0, c.end})
		if ok != c.ok || cut != c.cut {
			t.Errorf("%q: %d %v, want %d %v", c.text, cut, ok, c.cut, c.ok)
		}
	}
	s := []rune("가 box3개")
	if cut, ok := digitCut(s, [2]int{2, 6}); !ok || cut != 5 {
		t.Fatal("a run that begins inside the text", cut, ok)
	}
}
