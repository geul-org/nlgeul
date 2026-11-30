package parse

import (
	"regexp"
	"slices"

	"github.com/geul-org/nlgeul/pkg/data"
	"github.com/geul-org/nlgeul/pkg/rule"
)

// Numbers (decision 014-31). A run of digits is a number; a sign
// between two runs of digits is judged by a graph for each of its
// candidates, and a candidate that stands joins the runs into one number.
// numName is what a number is called in the output; numGraph names the
// graph of a run of digits.
const (
	numName  = "수"
	numGraph = "수:숫자열"
)

// The forms of a number's name by the letters it is written in
// (numberNameOf): digits, Hangul syllables, Chinese characters, Roman
// numeral letters. Any other letters (a circled number, one Latin letter)
// keep the name with no form. englishForm is the form of a number written
// in English, which the reading that finds it names (englishNumName).
const (
	decimalForm = "십진"
	hangulForm  = "한글십진"
	hanjaForm   = "한자십진"
	romanForm   = "로마십진"
	englishForm = "영문십진"
)

// numberNames are the names a number is given (numberNameOf, and
// englishNumName): the kind 수 with each of its forms, the names the
// tables of special letters give a letter that writes a number
// (formNumberNames) and the name of one Latin letter.
var numberNames = append(append([]string{numName, numName + ":" + decimalForm, numName + ":" + hangulForm, numName + ":" + hanjaForm, numName + ":" + romanForm, numName + ":" + englishForm}, formNumberNames...), latinLetterName, orderLetterName)

// The letters written where a number stands that are named by their
// own shape (numberNameOf): a letter that writes a number in a shape of
// its own is named as the tables of special letters name it (①[:원:수],
// ⑴[:괄호:수]: letterName), and one Latin letter (n of n개) is
// latinLetterName; a parenthesized Hangul letter (㈎[:괄호:한글]) is no
// number.
const latinLetterName = "특수:로마자"

// shapeNumberNames are the names a number is given by the shape of its
// one letter (letterName).
var shapeNumberNames = append(slices.Clone(formNumberNames), latinLetterName, orderLetterName)

// plainNumName is the name that holds a number's plain 수 whatever its
// letters are (numberNameOf is not asked): the letter that numbers an
// item of a law (사목: 사 is no numeral 사). nameOf reads it as the kind
// 수 with no form.
const plainNumName = numName + ":"

// orderLetterName names the Hangul letter that numbers an item of a law
// where a number stands (가 of 가목: orderLetter): the kind 차례, an
// order, and in it a Hangul letter; it is no numeral. determinerName
// names a word that stands where a number stands before a unit and is
// no numeral (몇, 여러: nativeAlone words that hangulNumeral does not
// read): the word table's reading of it, a determiner, with the unit
// after it read as after a number (몇[ko:열쇠:관형사]+개[ko:단위:개]).
const (
	orderLetterName = "차례:한글"
	determinerName  = "열쇠:관형사"
)

// romanNumName and englishNumName name a number whose letters do not
// tell the way it is written (numberNameOf reads Latin letters as no
// form): a Roman numeral written in Latin capitals (XIV) and a number
// written in English (two). loneNumberGraph names the graph of a number
// that is no run of digits read where nothing in its word tells that it
// is a number (no unit is written onto it: 사십 before 년 written apart,
// II after a name, two): loneNumbers.
const (
	romanNumName    = numName + ":" + romanForm
	englishNumName  = numName + ":" + englishForm
	loneNumberGraph = "수(홀로 섬)"
)

// bigFrontGraph names the graph of a greater number written in Hangul
// right before the digits of the same number (천500억): bigFront.
const bigFrontGraph = "큰 수(숫자 앞)"

// hexName and binForm name the other ways a run reads as a number: a
// run that is 0x and then hexadecimal digits is the number named
// 수:16진법 (the only candidate of it); a number of digits 0 and 1 only
// is read a second time as 수:2진법. The prefix is the lower case 0x
// only.
const (
	hexName  = "수:16진법"
	binForm  = "2진법"
	hexLead  = "0x"
	hexDigit = "0123456789abcdefABCDEF"
)

// signShapes give, sign by sign, the candidates that join runs of digits
// and the shape each asks of them, in the order they are named (the
// tilde and its variants, a range each, are added by tildeShapes); of the
// same letters read two ways the one named first comes first. Numbers
// joined by a slash are a fraction before a date: the orthography's
// appendix on punctuation gives the slash between numbers as the way to
// write a fraction (빗금 (3): 3/4분기, 3/20) and no date written so.
// A ratio joins two numbers or more with colons, with no bound on how
// many (57:23:20; of three numbers that fit a time the time is named
// first: 10:30:15).
// A join is printed as shownAs names it: 자릿수 as a number, 범위 as
// 수:범위, 전화 as 열:전화 (shownNames). The fraction's join is printed
// as no name of its own: its word is sent up as the two numbers and the
// slash between them (fractionWord).
var signShapes = tildeShapes(map[rune][]rule.Shape{
	',': {{Of: "자릿수:,", Min: 2, Lens: [][2]int{{1, 3}, {3, 3}}}},
	'–': {
		{Of: "범위:–", Min: 2, Max: 2},
		{Of: "빼기:–", Min: 2, Max: 2},
		{Of: "날짜:–", Min: 3, Max: 3, Lens: [][2]int{{4, 4}, {1, 2}}, Vals: [][2]int{{1, 9999}, {1, 12}, {1, 31}}},
		{Of: "전화:–", Min: 3, Max: 3, Lens: [][2]int{{2, 4}, {3, 4}, {4, 4}}, Head: "0"},
	},
	'-': {
		{Of: "범위:-", Min: 2, Max: 2},
		{Of: "빼기:-", Min: 2, Max: 2},
		{Of: "날짜:-", Min: 3, Max: 3, Lens: [][2]int{{4, 4}, {1, 2}}, Vals: [][2]int{{1, 9999}, {1, 12}, {1, 31}}},
		{Of: "전화:-", Min: 3, Max: 3, Lens: [][2]int{{2, 4}, {3, 4}, {4, 4}}, Head: "0"},
	},
	':': {
		{Of: "시각::", Min: 2, Max: 3, Lens: [][2]int{{1, 2}, {2, 2}}, Vals: [][2]int{{0, 24}, {0, 59}}},
		{Of: "비율::", Min: 2},
	},
	'/': {
		{Of: fractionKind + ":/", Min: 2, Max: 2},
		{Of: "날짜:/", Min: 2, Max: 2, Lens: [][2]int{{1, 2}}, Vals: [][2]int{{1, 12}, {1, 31}}},
	},
	'.': {
		{Of: "날짜:.", Min: 3, Max: 3, Lens: [][2]int{{4, 4}, {1, 2}}, Vals: [][2]int{{1, 9999}, {1, 12}, {1, 31}}},
		{Of: "IP:.", Min: 4, Max: 4, Lens: [][2]int{{1, 3}}, Vals: [][2]int{{0, 255}}},
	},
})

// fractionKind names two numbers joined by a slash while a unit is
// read: the atom of the two stands as the stem of one word under this
// name, and that word is sent up with the stem as three parts
// (fractionWord): the number before the slash, the slash, named
// slashName as a slash that stands alone is, and the number after it
// (1[:수:십진]+/[:기호:빗금]+3[:수:십진]). The name is not printed. Only
// an atom whose letters are two numbers and one slash keeps it
// (fractionSides, fractionNames).
const (
	fractionKind = "나눔"
	slashName    = "기호:빗금"
)

// stopShapes are the shapes of a date of two numbers joined by a full
// stop, read only where a full stop stands right after the second
// number (the orthography's appendix on punctuation, 마침표 (3): it is
// written after the numbers of a date, 1919. 3. 1., 10. 1.~10. 12.):
// a month and a day (1.28.) and a year and a month (1961.12.). They
// come before the full stop's own joins: two numbers with a full stop
// after them are a date before a decimal, and the date holds that full
// stop (dateStopShapes: 1.28.[:수:날짜]). Without the full stop after
// them the date stands behind the decimal (plainShapes: 2.5, 3.1이닝).
var stopShapes = []rule.Shape{
	{Of: "날짜:.", Min: 2, Max: 2, Lens: [][2]int{{1, 2}}, Vals: [][2]int{{1, 12}, {1, 31}}},
	{Of: "날짜:.", Min: 2, Max: 2, Lens: [][2]int{{4, 4}, {1, 2}}, Vals: [][2]int{{1, 9999}, {1, 12}}},
}

// plainShapes are the shapes of a date and a time of two numbers joined
// by a full stop with no full stop asked after them: a month and a day
// (5.18, the name of a day: 4.3), a year and a month (1963.7), an hour
// and a minute (19.00). They come after the full stop's own joins: of
// the same letters the decimal and the version stay first, and the date
// and the time stand behind them as candidates. The orthography's
// appendix on punctuation writes a full stop between the numbers of a
// month and a day that name a day of a special meaning (3.1 운동, 8.15
// 광복); a time written so is no use of the norm (it parts the hour and
// the minute with a colon) but is met in writing. The ranges are those
// of the shapes of the other signs (날짜:/, 시각::).
var plainShapes = []rule.Shape{
	{Of: "날짜:.", Min: 2, Max: 2, Lens: [][2]int{{1, 2}}, Vals: [][2]int{{1, 12}, {1, 31}}},
	{Of: "날짜:.", Min: 2, Max: 2, Lens: [][2]int{{4, 4}, {1, 2}}, Vals: [][2]int{{1, 9999}, {1, 12}}},
	{Of: "시각:.", Min: 2, Max: 2, Lens: [][2]int{{1, 2}, {2, 2}}, Vals: [][2]int{{0, 24}, {0, 59}}},
}

// dateName is what numbers joined into a date are called (shownAs).
// dateStopShapes are the shapes of a date written with full stops whose
// last full stop, written right after its last number, is a letter of
// the date (dateStopStart: 2005.3.1., 1.28., 1961.12.): the date of
// three numbers (signShapes) and the two dates of two (stopShapes).
const dateName = numName + ":날짜"

var dateStopShapes = append([]rule.Shape{signShapes['.'][0]}, stopShapes...)

// nameSigns are the signs that join two runs of Latin letters and
// digits into one name when they are not both numbers: a slash joins
// the parts of a path (a/b), a hyphen two words that belong together
// (h-Cat).
var nameSigns = map[rune]string{'/': "경로:/", '-': "붙임:-"}

// hyphenName is what two runs a hyphen joins into a name are called
// (h-Cat[:열:붙임]), and orderNumName a number with the prefix 제 right
// before it (제3[ko:차례:십진]).
const (
	hyphenName   = "열:붙임"
	orderNumName = "차례:십진"
)

var nameOrder = []rune{'/', '-'}

// signOrder is the order the graphs of the signs of numbers are made in.
var signOrder = []rune("," + tildeSigns + "-:/.–")

var shownAs = map[string]string{
	"자릿수": numName,
	"소수점": decimalName,
	"날짜":  dateName,
	"시각":  numName + ":시각",
	"범위":  rangeName,
	"비율":  numName + ":비율",
	"빼기":  minusName,
	"전화":  "열:전화",
	"IP":  "열:IP",
	"파일명": "열:파일명",
	"도메인": "열:도메인",
	"버전":  "열:버전",
	"경로":  pathName,
	"붙임":  hyphenName,
	"차례":  orderNumName,
}

// rangeName is what two numbers a range sign joins are called, and the
// range sign read after a number and its unit (3~5[:수:범위]). joinedForms
// are the forms of the kind 수 that name numbers joined by a sign into
// what is no number itself (a date, a time, a range, a ratio:
// numberName).
const rangeName = numName + ":범위"

// decimalName is what a number written in digits is called: a run of
// digits (numberNameOf) and two runs of digits a point joins (3.5). The
// rules that read a run of digits as a number and not a number written
// with a point tell the two apart by the point in the letters (pointed).
const decimalName = numName + ":" + decimalForm

var joinedForms = []string{"날짜", "시각", "범위", "비율"}

// headSigns stand at the very front of a number: a sign, or money.
// headShown is what a number that begins with one is called, by the
// name of the sign's graph (부호:- is 부호:음, 돈:$ is 돈:달러).
var headSigns = data.Must(loadHeads(data.Must(data.Rows("number-heads", 3))))
var headShown = headNames(data.Must(data.Rows("number-heads", 3)))

var headOrder = data.Must(data.Runes("number-heads", 3))

// unitWords are read as units only right after a number (대, 분, 일,
// 시, 자 and 배 are common inside words). The table is closed. A longer
// unit and a shorter one that ends it are both read where they fit
// (3개월 is 개월; 개 alone leaves 월 to the next word). unitWords are
// the letters a unit is written with, in the order of the table's lines
// (units.tsv), each once; unitRows are the table's lines, letters and
// name (the second column) that follows unitLabel. One letter may stand
// on two lines with two names (m is 미터 and 분): each line makes its
// own graph, so that both candidates are read.
var unitWords = data.Must(data.Column("units", 2))
var unitRows = data.Must(data.Rows("units", 2))

// Places after a number: a greater number (만, 천), 여 (more than), a
// unit, 째 (an order).
const (
	placeBig = iota + 1
	placeOver
	placeUnit
	placeOrder
)

// tildeSigns are the range signs read after a number and its unit: the
// tilde and its variants (tilde operator, fullwidth tilde, wave dash).
const tildeSigns = "~∼～〜"

const (
	unitLabel = "단위:"
	overName  = "접미:여"
	overForm  = "여"
	orderName = "차례:째"
	tildeName = "범위:~(단위 뒤)"
	// loneUnitGraph names the graph of a unit (m, km, kg, 년, 도) read as
	// the stem of a word with no number written onto it (700 m, 사십 년):
	// loneUnits.
	loneUnitGraph = "단위(수와 띄어 씀)"
)

// orderHead is the prefix 제 (第) right before a number (제1항, 제36조): it
// tells an order, as 째 after a number does, and its graph orderHeadName
// takes the branch of 째's name (차례). It joins the number where a word
// begins (nothing or a sign before it) or right after the end of a number
// (a digit, or a unit right after a digit: 제36조제1항, 제3조의2제1항).
const (
	orderHead     = '제'
	orderHeadName = "차례:제"
)

// guessUnitName names letters right after a run of digits that no table
// lists and that are read as a unit by their shape alone (BU of 1688BU:
// guessCut): the kind 추정, a guess, and in it what the letters are
// guessed to be, a unit. The letters are not written into the name, as
// a unit of the table's are (unitLabel). guessLimit is how many letters
// such a unit may have (guessMax: the table's longest unit written in
// Latin letters alone).
// guessJoins are the signs written inside one number (the comma of
// 1,688 and the point of 3.5): a run of digits tied by one of them onto
// the digits before guessed letters is the same number (guessJoined).
const (
	guessUnitName = "추정:단위"
	guessJoins    = ",."
)

var guessLimit = guessMax(unitWords)

// sinoUnits are the units read after a run of digits or a Sino-Korean
// numeral only, not after a native numeral (sino-units.tsv): 인 (人, the
// standard dictionary's dependent noun that counts people after a
// Sino-Korean number: 삼 인, 5인; 한인 and 네인 hold no number).
var sinoUnits = data.Must(data.Column("sino-units", 1))

// unitSuffixes stand after a number and its unit, where 째 stands
// (백 원짜리, 다섯 개가량, 세 명당): suffixes, as 째 and 여 are. The table
// of suffixes (suffixes.tsv) files each under its place.
// bareSuffixes are those read after a unit with no number before it
// too (bareUnits: ㎡당, kg당): the standard dictionary's suffix -당 stands
// after a number or a unit (마리당 삼천 원, 시간당 얼마).
const (
	setAfterUnit = "수와 단위 뒤"
	setAfterBare = "수 없는 단위 뒤에도"
)

var unitSuffixes = append(suffixFormsOf(suffixRows, suffixAfterUnit), suffixFormsOf(suffixRows, suffixBare)...)
var bareSuffixes = suffixFormsOf(suffixRows, suffixBare)

// romanLatin is the shape of a Roman numeral written in the Latin
// capitals I, V and X: tens, then ones, each in the numeral's own order
// (romanWritten). romanHidden is the letter that, repeated alone, stands
// for what is not told (XX, XXX: romanSure). romanCount is how many
// numerals that shape writes (1 to 39). The Roman numeral letters of
// Unicode (Ⅲ) are told by the tables of special letters (romanLetters).
var romanLatin = regexp.MustCompile(`^X{0,3}(IX|IV|V?I{0,3})$`)

const (
	romanHidden = "X"
	romanCount  = 39
)
