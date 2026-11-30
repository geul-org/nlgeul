//ff:func feature=parse type=helper control=iteration dimension=1
//ff:what apartHead — do Hangul syllables begin with a word the spelling rules write apart from the word before it: a title of article 48 (titleWords: 씨, 양, 교수) or a dependent noun after a nominal of article 42 (afterNounWords: 내, 중)
package parse

import (
	"slices"
	"strings"
)

func apartHead(hangul string) bool {
	for _, w := range slices.Concat(titleWords, afterNounWords) {
		if strings.HasPrefix(hangul, w) {
			return true
		}
	}
	return false
}
