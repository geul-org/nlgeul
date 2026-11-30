//ff:func feature=parse type=reader control=sequence
//ff:what trimmed — where the letters of a unit that are read begin and end (in letters), the signs at its edges left out, keeping a sign that belongs to a number there (one that stands at a number's front: -3, $40; a sign of the unit table at its end: 50%, 3℃, and after greater numbers written onto digits: 17억㎥) and the signs that belong to a name: a path's head and the slash at its end and the closing curly bracket of a part of it to be filled in (slotKept: /users/{id}), the dashes of an option, and $ _ . before Latin letters, and a sign of the unit table at its head that a suffix read after a unit with no number is written onto (unitKept: ㎡당), and the asterisk of a glob that begins a name bound by hyphens (globKept: *-LENGTH-*WORD), and the one full stop right after initials written with full stops (initialsStart: U.S., B.G.) or right after a date written with full stops (dateStopStart: 2005.3.1., 2013.10.: the full stop is a letter of the date); 0 and 0 when nothing is read; a unit of signs alone that begins with a path's head that stands with no name (loneHead: ~/) has that head read
package parse

import (
	"slices"
	"strings"
	"unicode"

	"github.com/geul-org/nlgeul/pkg/rule"
)

func trimmed(field string) (int, int) {
	s := trimSigns(field)
	all := []rune(field)
	if len(s) == 0 {
		return 0, loneHead(all)
	}
	from := len([]rune(field[:strings.Index(field, string(s))]))
	to := from + len(s)
	if _, ok := headSigns[atOf(all, from-1)]; ok && unicode.IsDigit(s[0]) && !rule.RunRune(atOf(all, from-2)) {
		from--
	}
	if slices.Contains(unitWords, string(atOf(all, to))) && numberEnd(s) {
		to++
	}
	from = headKept(all, from)
	from = unitKept(all, from)
	from = globKept(all, from, to)
	to = slotKept(all, from, to)
	if atOf(all, to) == '/' && strings.ContainsRune(string(all[from:to]), '/') {
		to++
	}
	if atOf(all, to) == '.' && atOf(all, to+1) != '.' && (initialsStart(all[:to+1], to+1) >= from || dateStopStart(all, to+1) >= from) {
		to++
	}
	return from, to
}
