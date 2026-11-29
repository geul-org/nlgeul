//ff:func feature=parse type=reader control=sequence
//ff:what pathBegins — does a path begin at i inside a unit: the head ~/ (pathInner) written right onto a Hangul syllable with a name after it (a letter of a run or the dot of a hidden name: 뒤~/a/b.md, 값~/.x/y), where the cutter ends the unit so that the path is a unit of its own as it is after a space; not in a span of code, nor inside a stretch special knows from the unit's beginning (an address, a path)
package parse

import "github.com/geul-org/nlgeul/pkg/rule"

// pathInner is the head of a path that begins one inside a unit as
// well: a tilde with a slash right after it and a name after the slash
// is the home directory's sign, and no reading of a tilde between two
// words (a range: 서울~부산) has that slash.
const pathInner = "~/"

func (c *cutter) pathBegins(i int) bool {
	if i < 1 || i+2 >= len(c.r) || c.inside[i] || string(c.r[i:i+2]) != pathInner || rule.JongOf(c.r[i-1]) < 0 {
		return false
	}
	return (rule.RunRune(c.r[i+2]) || c.r[i+2] == '.') && !c.special(i)
}
