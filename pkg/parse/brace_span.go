//ff:func feature=parse type=helper control=iteration dimension=1
//ff:what braceSpan — where a pair of curly brackets around one name stands when the bracket at i is one of the two ({id}, {project-id}: the opening one and the closing one, with letters of a run or signs that join a name's parts between them and nothing else); -1 and -1 when the letter at i is no curly bracket, nothing stands between the two, or another letter comes before the other bracket
package parse

import (
	"strings"

	"github.com/geul-org/nlgeul/pkg/rule"
)

// slotBraces are the brackets that stand around the name of a part of
// a path that is filled in later (/users/{id}).
const slotBraces = "{}"

func braceSpan(r []rune, i int) (int, int) {
	step := 1 - 2*strings.IndexRune(slotBraces, r[i])
	if step > 1 {
		return -1, -1
	}
	k := i + step
	for k >= 0 && k < len(r) && (rule.RunRune(r[k]) || strings.ContainsRune(nameJoins, r[k])) {
		k += step
	}
	if k < 0 || k >= len(r) || k == i+step || r[k] == r[i] || !strings.ContainsRune(slotBraces, r[k]) {
		return -1, -1
	}
	return min(i, k), max(i, k)
}
