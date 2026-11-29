//ff:func feature=parse type=reader control=iteration dimension=1
//ff:what pathSlot — is the curly bracket at i one of a pair around one name ({id}: braceSpan) written right after a slash of a path its unit begins with (~/a/{id}/, /users/{id}): such brackets are letters of the path, a part of it to be filled in, and no sign of a pair that cuts the unit; not in a span of code, and not when the letters from the unit's beginning to the bracket are no path that ends in a slash or have no name among them (/{id}: a head alone)
package parse

import (
	"unicode"

	"github.com/geul-org/nlgeul/pkg/rule"
)

// The unit begins where the cutter stands (at) or right after the last
// space before the bracket, whichever is later.
func (c *cutter) pathSlot(i int) bool {
	open, _ := braceSpan(c.r, i)
	if open < 1 || c.inside[i] || c.r[open-1] != '/' {
		return false
	}
	from, named := open, false
	for from > c.at && !unicode.IsSpace(c.r[from-1]) {
		from--
		named = named || rule.RunRune(c.r[from])
	}
	name, end := special(c.r[from:open])
	return named && name == pathName && end == open-from
}
