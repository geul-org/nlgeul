//ff:func feature=parse type=reader control=iteration dimension=1
//ff:what TestNameSuffixStream — read as a stream with words-name.tsv: the suffix 이 after a name that ends in a consonant is a candidate beside the subject and the complement particle at the unit's end with nothing after it (before a comma, an exclamation mark, a full stop, a question mark or no sign), behind the subject particle, and with a particle after it as before; after an adverb and after a dependent noun it is not read
package parse

import (
	"strings"
	"testing"
)

func TestNameSuffixStream(t *testing.T) {
	r := streamReader(t, "words-name.tsv")
	suffixed := "영숙[ko:열쇠:체언]+이[ko:접미:이]\n"
	for _, c := range []struct {
		sentence   string
		has, lacks []string
	}{
		{"영숙이, 가자", []string{suffixed, "영숙[ko:열쇠:체언]+이[ko:주격:이]\n", "영숙[ko:열쇠:체언]+이[ko:보격:이]\n"}, nil},
		{"영숙이! 가자", []string{suffixed, "영숙[ko:열쇠:체언]+이[ko:주격:이]\n"}, nil},
		{"\"길동이!\"", []string{"길동[ko:열쇠:체언]+이[ko:접미:이]\n", "길동[ko:열쇠:체언]+이[ko:주격:이]\n"}, nil},
		{"영숙이가 온다", []string{"영숙[ko:열쇠:체언]+이[ko:접미:이]+가[ko:주격:가]\n"}, nil},
		{"영숙이 온다", []string{"영숙[ko:열쇠:체언]+이[ko:주격:이]\n", suffixed}, nil},
		{"영숙이. 가자", []string{"영숙[ko:열쇠:체언]+이[ko:주격:이]\n", suffixed}, nil},
		{"영숙이? 가자", []string{"영숙[ko:열쇠:체언]+이[ko:주격:이]\n", suffixed}, nil},
		{"꼬박이, 온다", nil, []string{"이[ko:접미:이]"}},
		{"온 듯이, 가자", nil, []string{"이[ko:접미:이]"}},
	} {
		checkLines(t, c.sentence, streamText(r, c.sentence), c.has, c.lacks)
	}
	if all := streamText(r, "영숙이 온다"); strings.Index(all, "영숙[ko:열쇠:체언]+이[ko:주격:이]\n") > strings.Index(all, suffixed) {
		t.Fatal("the subject particle comes before the suffix", all)
	}
}
