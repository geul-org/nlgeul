//ff:func feature=parse type=helper control=sequence
//ff:what slashAt — where the one slash of a unit stands when the unit is two runs of Latin letters and digits joined by that slash (VR/AR, src/main: what is read as a path for the slash alone), with nothing after the second run but Hangul syllables (a particle written onto it) and then signs with no letter after them: the place of the slash in the unit's letters; -1 for any other unit (no slash or more than one, a head of a path before the first run: ./a, ~/a, a dot and letters after the second run: a/b.txt, a run that is not Latin letters and digits, or a first run of digits alone: 1/3, 120/80mmHg and 1/f are a number over something, read as a number is)
package parse

import (
	"regexp"
	"unicode/utf8"
)

// slashShape is the shape slashAt takes: its first group is the first
// run, its second the second.
var slashShape = regexp.MustCompile(`^([\p{Latin}\p{Nd}_]+)/([\p{Latin}\p{Nd}_]+)[가-힣]*[^\p{L}\p{N}/_]*$`)

var digitRun = regexp.MustCompile(`^\p{Nd}+$`)

func slashAt(s []rune) int {
	m := slashShape.FindStringSubmatch(string(s))
	if m == nil || digitRun.MatchString(m[1]) {
		return -1
	}
	return utf8.RuneCountInString(m[1])
}
