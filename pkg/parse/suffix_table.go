package parse

import "github.com/geul-org/nlgeul/pkg/data"

// nounSuffixes are the Sino-Korean suffixes read right after a nominal
// of the word table (보장+률, 팀+당), one marker each, named 접미:<form>:
// the lines of the table of suffixes whose place is after a nominal.
// 률 and 율 stand where 들 stands in a chain: particles and the copula
// follow them (보장+률+이+다). 당 (當, for each: 팀당 두 명, 가구당 소득; the
// standard dictionary's suffix -당 after a number or a unit, here after
// a nominal that is counted by) ends its word: no particle is read after
// it (rule.LinkLast), as the dictionary's examples have it before the
// amount it tells of (마리당 삼천 원, 시간당 얼마), so that a word of the
// noun 당 (堂, 黨) with a particle is not cut so (경로당에). 사 is the
// suffix written onto a name or a nominal for a company or a body, a
// person of a trade, a temple, a history and so on (the dictionary's
// -사 社, 師, 士, 寺, 史 …: 구글사, 전담사); it has one name, 접미:사,
// whatever it means, and particles and the copula follow it. 용 (用, for
// a use or a user: 사업용, 파괴용) is read the same way, and after a run of
// Latin letters and digits the table lists no word of (OTS용: suffixedRun)
// every suffix is read as after a nominal. 별 (別, each: 사업자별로, 필지별) is
// read the same way after any nominal of the table, one syllable too
// (시별); the noun 별 (a star) stays a candidate. 제 (制, a system: 연봉제, 교대제) is read the same way,
// but not where a number follows it (요추제1, 갑제13: the prefix 제 of the number, orderJoint). 권 (權, a right: 환매권, 편성권) is read the same way. Where
// the stem and the suffix are two words of the table written together
// (twoWords: 기동+전사 before 기동전+사) it stands behind them. They are read only with a word table (addWide),
// the word before must be a nominal of it, and where the stem and the
// suffix together are a word of the table (합격률) the suffix reading stands
// behind that word: the graph suffixGateOf. 률 is read after a final consonant
// other than ㄴ and 율 after a vowel or ㄴ (「한글 맞춤법」 제11항 붙임 1:
// after a vowel or ㄴ 률 is written 율: 증가율, 출산율); 당 and 사 after anything.
// They have no count: each costs what its syllables would cost as stem syllables.
//
// All the suffixes are written in one table (suffixes.tsv), a line a
// suffix and a place: suffixRows. Its columns tell where the suffix
// stands (after a nominal, after a number and its unit, after a unit
// with no number too) and, for one read after a nominal, what must stand
// before it, whether particles follow it, whether a stem of one syllable
// takes it, and whether it is read right after a number too.
var suffixRows = data.Must(data.Each("suffixes", 6, suffixRowOf))

var nounSuffixes = nounSuffixesOf(suffixRows)

// numberSuffixes are the suffixes of nounSuffixes read right after a
// number too (the table's last column): 사 (three companies named and then
// 3사, 제2사) and 용 (4용). A number is a nominal (a numeral), so the gate of a
// suffix passes it as one (suffixedNumber); after a number and its unit the
// suffix is read as any particle chain is (6개사). The noun 사 read
// apart from the number stays a candidate.
var numberSuffixes = suffixFormsOf(suffixRows, suffixNumber)

// longSuffixes are the suffixes of nounSuffixes read only after a stem
// of two syllables or more (the table's fifth column): 용, 제, 권 (not 별). A word of one
// syllable and such a suffix is a word of its own that the word table
// holds (군용), and where it holds none the letters are another word's:
// shortStem.
var longSuffixes = suffixFormsOf(suffixRows, suffixLong)

// What a line of the table of suffixes tells, as bits: where the suffix
// stands (after a nominal; after a number and its unit; after a unit with
// no number before it too), that only a stem of two syllables or more
// takes it, and that it is read right after a number too.
const (
	suffixNoun = 1 << iota
	suffixAfterUnit
	suffixBare
	suffixLong
	suffixNumber
)

// The names the table of suffixes is written with: the place of a
// suffix, how long the word before a suffix read after a nominal must be,
// and whether such a suffix is read right after a number.
var (
	suffixPlaces  = map[string]int{nominalPlace: suffixNoun, setAfterUnit: suffixAfterUnit, setAfterBare: suffixBare}
	suffixLengths = map[string]int{"한 음절도": 0, "두 음절 이상": suffixLong}
	suffixNumbers = map[string]int{"읽지 않음": 0, "읽음": suffixNumber}
)
