//ff:func feature=parse type=reader control=iteration dimension=1
//ff:what guessJoined — may the k-th run be cut before letters guessed to be a unit, by the runs before it: each run a sign would tie onto its digits (ties: a full stop, a slash or a hyphen always, another sign of numbers after a run of digits) is a run of digits tied by a sign written inside one number (guessJoins: 1,688BU, 3.5BU); a run tied by a sign that joins two numbers or two names (3~5BU, 120/73BU, F-35BU) holds the cut back
package parse

import (
	"strings"

	"github.com/geul-org/nlgeul/pkg/rule"
)

func (sc *scan) guessJoined(runs [][2]int, k int) bool {
	for i := k; i > 0 && runs[i-1][1]+1 == runs[i][0]; i-- {
		left := runs[i-1]
		sign := sc.s[left[1]]
		digits := sideOf(string(sc.s[left[0]:left[1]]))&rule.SideDigit != 0
		_, shaped := signShapes[sign]
		_, named := nameSigns[sign]
		if sign != '.' && !named && !(shaped && digits) {
			return true
		}
		if !digits || !strings.ContainsRune(guessJoins, sign) {
			return false
		}
	}
	return true
}
