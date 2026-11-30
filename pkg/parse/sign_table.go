package parse

import (
	"github.com/geul-org/nlgeul/pkg/data"
)

// The signs that are named where they stand at the edges of a unit or
// alone (the full stop has its own graphs: stopNames), each with its
// candidates in the order they are printed. A candidate is a graph of its
// own (signGraph). A sign with no candidate that stands, and a sign that
// is not in the table, is sent up as its letters with no name: no
// letter of a sentence is dropped.
var signNames = data.Must(loadSigns(data.Must(data.Rows("signs", 3))))
var signOrderNamed = data.Must(data.Runes("signs", 3))

// noForm is written in the second column of a name in the table of
// signs when the table does not give it: the code makes it (headingName).
const noForm = "-"

// roleNames are the candidates of a sign by what it does for the words
// after it (a heading, a topic, the name of what is meant) and not as
// the sign itself. When only such candidates stand, the sign's letters
// with no name are sent up beside them. headingName is the kind of a
// heading, printed with the number of the signs in a row after a colon
// (## is 제목:2).
var roleNames = []string{headingName, "기호:태그", "기호:명칭"}

const headingName = "제목"

// bareSignName is the name of the backslash (\[:기호:역빗금]).
const bareSignName = "기호:역빗금"

// arrowSigns stand right next to < or > in a run that is no bracket
// (->, =>, <=, >=).
const arrowSigns = "-="

// stopSigns are the signs that close the words before them inside a
// unit (stopAt): the full stop, the comma (and its full-width form ，)
// and the ellipsis (…, the same sign as ...). Such a mark is a word of
// its own, as it is at a unit's edge (stopWords: 가,나 is 가, , and 나).
const stopSigns = ".,…，"

// oneSigns are the marks that are read one by one where they stand in a
// row, at a unit's edge (sameRuns) and inside it (stopAt): the comma and
// the semicolon (,, is two commas, ;; two semicolons). A run of them has
// no name of its own, as a run of dots (줄임표) or of question marks has.
const oneSigns = ",;"

// apartSigns are the signs that, between letters of a unit, are also read
// as a word of their own (a candidate added beside the one that keeps
// them in the word): the middle dots and their variants (‧ ․ •), the
// slash, the tilde and its variants (∼ ～ 〜), the dashes (― —) and the
// colon (when its sides are not both Latin letters or digits: EPI:입자),
// the signs of bareApart, and the question mark and the exclamation
// mark (askSigns: 왔나?그래 is 왔나, ? and 그래);
// the slash and the tildes only with Hangul on both sides (their graphs).
// cutSigns are the signs that cut a sentence into units where they stand
// between letters (cutter): the plus and its full-width form (＋).
const (
	apartSigns = "·ㆍ・‧․•/" + tildeSigns + "―—:" + plainDashes + bareApart + askSigns
	cutSigns   = "+＋"
)

// askSigns are the marks that end a sentence that asks or exclaims: the
// question mark and the exclamation mark. Between letters of a unit each
// is also read as a word of its own (apartSigns), named as it is at a
// unit's edge (?[:기호:물음표], ![:기호:느낌표]); a mark that closes the words
// before it (stopSigns) right after one is a word of its own too
// (stopWords: 교차?…다음 is 교차, ?, … and 다음).
const askSigns = "?!"

// bareApart are the signs with no name that are also read as a word of
// their own between letters of a unit (apartGraph): the equals sign with
// a letter that is no Latin letter or digit on one side (값=3 is 값, =
// and 3; a=1 stays one name). They are printed as their letters with no
// name, as they are at a unit's edge. apartName names their graphs
// (글자 사이:=).
const (
	bareApart = "="
	apartName = "글자 사이:"
)

// plainDashes are the signs written for a dash that are drawn with too:
// the hyphen, one or a row of any length (a typescript's -- and ---),
// and the box-drawing line ─ (U+2500). A row of them is also a rule
// across a page, the line of a table, a frame, the shaft of an arrow,
// and one hyphen a list's mark, a minus or the sign that binds two
// words; so each has a graph that reads its place (dashGraph), and a
// place that speaks against the dash leaves the letters with no name.
// Between letters of a unit a row of two hyphens or more and the
// box-drawing line are also read as a word of their own (apartSigns);
// one hyphen there is so read only between two Hangul syllables
// (그는-나에게는), beside the candidates that keep it in a word (it
// binds words too: 원-달러).
const plainDashes = "-─"

// jointName is the candidate of the one hyphen the cutter cuts out
// between two amounts written with no space (minusCut: 2021년-2030년),
// read as the hyphen that joins the two (-[:붙임:-]), behind its letters
// with no name (jointGraph, jointBranches).
const jointName = "붙임:-"

// minusName is the candidate of one hyphen alone as the minus of a sum
// (가 - 나), printed as the minus between two numbers is
// (10-20[:기호:빼기]).
const minusName = "기호:빼기"

// textMarks are the punctuation marks of a sentence that may stand
// right next to a dash (다---. and ─.” and (密告狀)——?): the marks that
// end or pause a sentence and the signs of a pair but < and >, which
// with a hyphen draw an arrow. Any other sign next to a row of plain
// dashes draws something with it (drawn).
const textMarks = ".,?!…，:;·\"'“”‘’()[]{}「」『』《》〈〉｢｣【】〔〕（）"

// sumBrackets are the opening brackets a sum is written in (가 × [나 -
// 다], (= 가 - 나), {가 - 나}): one hyphen alone inside one that stands
// open is read as a minus before a dash (sumPlace).
const sumBrackets = "([{（［｛"
