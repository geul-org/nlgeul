//ff:func feature=parse type=reader control=iteration dimension=1
//ff:what joinChain — judge each sign of a chain of runs (told whether a full stop stands right after the chain's last run: MarkStopped) and note the atoms: runs stay joined across a sign that a joining candidate stands for, the names of the joins in order, as they are printed (shownNames), with 열:붙임 last (hyphenLast); the sign kept at the head of the first run ($HOME, .env) is no letter of its side before a slash (.cache/db is a path as cache/db is; before a dot or a hyphen it stays one, and that run joins nothing); an atom made of runs of digits is a number, and so is a run that is 0x and hexadecimal digits (named 수:16진법), and a run of the Roman numeral letters of Unicode alone (romanLetters: Ⅱ, ⅳ; named 수:로마십진)
package parse

import (
	"strings"

	"github.com/geul-org/nlgeul/pkg/rule"
)

func (sc *scan) joinChain(chain [][2]int) {
	labels, signs := make([]string, len(chain)), make([]rune, len(chain)-1)
	for i, r := range chain {
		labels[i] = string(sc.s[r[0]:r[1]])
		if i < len(signs) {
			signs[i] = sc.s[r[1]]
		}
	}
	if len(signs) > 0 && signs[0] == '/' {
		labels[0] = strings.TrimLeft(labels[0], runHeads)
	}
	start, names, num := chain[0][0], []string(nil), true
	stopped, end := 0, chain[len(chain)-1][1]
	if end < len(sc.s) && sc.s[end] == '.' {
		stopped = rule.MarkStopped
	}
	for k, r := range chain {
		num = num && sideOf(labels[k])&rule.SideDigit != 0
		var joined []markCandidate
		if k < len(signs) {
			m := signFacts(labels, signs, k)
			m.Facts |= stopped
			joined = sc.judgeMark(sc.ix.signs[signs[k]], m, string(signs[k]))
		}
		if len(joined) > 0 {
			names = union(names, markNames(shownNames(joined)))
			continue
		}
		if len(names) == 0 && start == r[0] && hexRun(labels[k]) {
			sc.closeAtom(start, r[1], []string{hexName}, true)
		} else if len(names) == 0 && start == r[0] && romanLetters(labels[k]) {
			sc.closeAtom(start, r[1], []string{romanNumName}, true)
		} else {
			sc.closeAtom(start, r[1], hyphenLast(names), num)
		}
		start, names, num = r[1]+1, nil, true
	}
}
