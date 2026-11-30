package parse

import "github.com/geul-org/nlgeul/pkg/data"

// prefixes are the prefixes read at the head of a word (prefixes.tsv),
// one part each, named 접두:<form> and printed before the stem
// (개[ko:접두:개]+귀엽[ko:열쇠:형용사]+다[ko:맺음:다]). A prefix is read only with a word
// table and only written onto what it takes with no space between: a
// nominal or a predicate's stem of the word table (낱말), or a number,
// a run of digits with or without the prefix 제 (수: 갑[ko:접두:갑]+제9[ko:차례:십진]).
// Where the prefix and the word after it together are a word of the
// table it stands behind that word (the whole word stands first, as with a
// suffix: 재검토); it is not read before a word no table lists. A word of one syllable after
// a prefix is the word table's business (왕비), so the word after it is of
// two syllables or more; the prefixes whose third column says so are
// read before a predicate's stem of one syllable too (개+좋+아). The
// letters stay a word of their own as well (개 the noun before a word
// written onto it): the two stand as candidates. A prefix has one name
// whatever it means, and no count: it costs what its syllables would
// cost as stem syllables.
var prefixes = data.Must(data.Each("prefixes", 3, prefixOf))

// prefixKind is the kind of a prefix's name.
const prefixKind = "접두"

// What a prefix takes after it.
const (
	prefixWord = 1 + iota
	prefixNumber
)

// The names the table of prefixes is written with: what a prefix takes
// after it and whether it takes a predicate's stem of one syllable.
var (
	prefixTakes  = map[string]int{"낱말": prefixWord, "수": prefixNumber}
	prefixShorts = map[string]int{"받지 않음": 0, "용언만": 1}
)

// prefixGate names the graph the word after a prefix must pass.
const prefixGate = "뒷말:낱말·수"
