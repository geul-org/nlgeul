package parse

import (
	"github.com/geul-org/nlgeul/pkg/data"
	"github.com/geul-org/nlgeul/pkg/rule"
)

// kindOrder is the order kinds are named in; kindLabel their names in
// a graph's name (열쇠:체언).
var kindOrder = []int{kindNominal, kindVerb, kindAdj, kindAdverb, kindDeterminer, kindInterjection, kindPreposition, kindConjunction}
var kindLabel = map[int]string{kindNominal: "체언", kindVerb: "동사", kindAdj: "형용사", kindAdverb: "부사", kindDeterminer: "관형사", kindInterjection: "감탄사", kindPreposition: "전치사", kindConjunction: "접속사"}

// aloneNames are the names of the kinds of kindAlone (열쇠:감탄사,
// 열쇠:전치사, 열쇠:접속사), in the order of kindOrder.
var aloneNames = []string{keyKind + ":" + kindLabel[kindInterjection], keyKind + ":" + kindLabel[kindPreposition], keyKind + ":" + kindLabel[kindConjunction]}

// kindTails says what may follow a stem of each kind: a nominal stands
// alone or takes particles or the copula; a verb stem takes slots and any closing,
// an adjective stem slots and the closings that are not the verbs'
// own, and neither stands alone; an adverb stands alone or takes
// auxiliary particles or case particles (앞서의, 이리저리로, 그리루: the
// user's decision of 2026-11-30 that such readings stand as candidates),
// and, as a weaker reading (adverbLoose), the copula; a determiner
// stands alone; an
// interjection, a preposition and a conjunction stand alone or take the
// particle 요.
var kindTails = map[int]int{
	kindNominal:      rule.TailBare | rule.TailAux | rule.TailPolite | rule.TailCase | rule.TailCopula,
	kindVerb:         rule.TailPred | rule.TailVerb | rule.TailExist,
	kindAdj:          rule.TailPred | rule.TailAdj,
	kindAdverb:       rule.TailBare | rule.TailAux | rule.TailPolite | rule.TailCase,
	kindDeterminer:   rule.TailBare,
	kindInterjection: rule.TailBare | rule.TailPolite,
	kindPreposition:  rule.TailBare | rule.TailPolite,
	kindConjunction:  rule.TailBare | rule.TailPolite,
}

// adverbLoose is what follows an adverb in a reading weaker than the
// adverb alone or with auxiliary particles: the copula, which stands
// after an adverb as after a nominal (아직이다, 그래서일까). The adverb's
// graph rebuts such a reading at the force forceAdverbLoose
// (adverbExcept). kindTails does not hold it: the adverb's graph lifts
// its exception for such a tail, and not when the tables give the stem
// as a nominal too (물론이다: the nominal takes the copula).
const adverbLoose = rule.TailCopula

// partKinds folds a word table's parts of speech into kinds; a part of
// speech not listed here is folded as the interjections are.
var partKinds = map[string]int{
	"명사": kindNominal, "대명사": kindNominal, "수사": kindNominal, "식별자": kindNominal,
	"동사": kindVerb, "보조용언": kindVerb, "형용사": kindAdj,
	"부사": kindAdverb, "관형사": kindDeterminer,
	"감탄사": kindInterjection, "전치사": kindPreposition, "접속사": kindConjunction,
}

// auxSet is the name of the closed set of auxiliary verbs in the
// grammar tables (ClosedWords).
const auxSet = "보조 용언"

// conjAdverbLabel is the kind of the conjunctive adverbs of the closed
// set (접속 부사:그리고).
const conjAdverbLabel = "접속 부사"

// closedKinds gives the kind of each closed set of the grammar tables.
// The auxiliary verbs after an 어/아 form are all verbs (있다 as an
// adjective is a main predicate, which the word table lists).
// closedTails says what may follow a closed-set word when there is no
// word table: a dependent noun stands alone or takes particles or the
// copula; an auxiliary verb's stem takes a predicate tail and does not
// stand alone; a determiner takes no slot or closing, but particles
// are let through (이 and 그 are pronouns too: 그의, 그에게); a
// conjunction stands alone or takes auxiliary particles.
var closedTails = map[string]int{
	"의존명사":  rule.TailBare | rule.TailAux | rule.TailPolite | rule.TailCase | rule.TailCopula,
	auxSet:  rule.TailPred | rule.TailVerb | rule.TailAdj | rule.TailExist,
	"관형사":   rule.TailBare | rule.TailAux | rule.TailPolite | rule.TailCase | rule.TailCopula,
	"접속 부사": rule.TailBare | rule.TailAux | rule.TailPolite | rule.TailCopula,
}

var closedKinds = map[string]int{"의존명사": kindNominal, auxSet: kindVerb, "관형사": kindDeterminer, "접속 부사": kindAdverb}

// closingSets are the lists of closings by what they take, as their
// table gives them (closing-sets.tsv), and wordSets this layer's own
// closed sets of words (the sets of closed-words.tsv that ClosedWords
// does not give).
var closingSets = data.Must(data.Sets("closing-sets", setVerbOnly, setDrop, setDropKnown, setLinkTaker, setHangul, setVerbExist, setDropNew, setQuoted, setNumberNoun, setShutBare, setDropCoda))
var wordSets = data.Must(loadWordSets(data.Must(data.Rows("closed-words", 2)), setBoundAux, setAuxMore, setPronounWord, setAskWord, setExistStem, setNegAdverb, setNumDet, setPointer, setPersonal, setAdnAdverb))

// verbClosings are the closings only verbs take: the present ㄴ다/는다
// (also before a quotation's 고, 면, 는), 는구나, 는군, 느라; the
// proposal 자 (the copula's stem takes 자 too, as the linking ending
// that joins two standings of one thing: 학자이자; the table cannot tell
// that ending from the proposal, which shares its name), ㅂ시다/읍시다;
// the quoting 자는, 자면, 자니, 자니까, ㄴ다니까, 는다니까, ㄴ다더라,
// 는다더라; purpose and intent 러, 려, 려고, 려면, 려다, 려는, 려던,
// 고자. The modifying 는 and 는데, 는지, 는가 are not here: 있다 and 없다
// take them. 느냐 is not here either (existClosings).
var verbClosings = closingSets[setVerbOnly]

// existClosings are the closings verbs take and, of the adjectives, only
// the stems of 있다, 없다 and 계시다 (existStems) take, and any stem
// right after the slot 시, 었 or 겠 (existSlots): 느냐 and the quoting
// 느냐는, 느냐며, 느냐면, 느냐면서, 느냐니까, as the dictionary gives
// 느냐 (없느냐, 좋았느냐, 좋겠느냐).
var existClosings = closingSets[setVerbExist]

var existStems = wordSets[setExistStem]

var existSlots = []string{honorName, slotLabel + "었", slotLabel + "았", slotLabel + "였", slotLabel + "ㅆ", slotLabel + "겠"}

// boundAux are the stems of the auxiliaries made of a dependent noun
// and 하다 or 싶다 (듯하다, 만하다, 법하다, 성싶다, 척하다 of the
// spelling rules' article 47, and the dictionary's other auxiliaries
// of that make): each is written right after a modifying closing (올
// 듯하다, 아는 척한다), where no other predicate stands. 직하다 is not
// here: it follows the naming closing ㅁ.
var boundAux = wordSets[setBoundAux]

// adnPrefix and namingPrefix begin the names of the modifying closings
// (꾸밈:은) and of the naming closings (이름:기, 이름:ㅁ).
const (
	adnPrefix    = "꾸밈:"
	namingPrefix = "이름:"
)

// predTails are the tails a predicate takes: a stem before one of them
// stands as a verb or an adjective.
const predTails = rule.TailPred | rule.TailVerb | rule.TailAdj | rule.TailExist

// pronouns are the determiners of the closed set that are pronouns
// too (이, 그, 저; the set 지시어 of closed-words.tsv, which ClosedWords
// gives too): with no word table one of them before particles or the
// copula is named a pronoun, not a determiner (그의, 저는); alone it
// stays a determiner.
var pronouns = wordSets[setPointer]

// pronounWords are pronouns this layer knows on top of the word
// table, which ClosedWords does not give: 네 (너 before 가, and 너의),
// 내 (나 before 가, and 나의), 제 (저 before 가, and 저의) and 니. The
// dictionary lists the first three as pronouns. 니 is 네 and 너 as they
// are said in speech (니가, 니 거, 니도); the dictionary has 니 only as a
// particle and an ending, and the word table has no row for it. With a
// word table each is a nominal whatever rows the table has for it (네
// is there only as a determiner, 니 not at all), named as the table's
// nominals are; without one they are not read (each would cut every
// word that begins with it).
var pronounWords = wordSets[setPronounWord]

// personalPronouns are the personal pronouns of the first and second
// person (나, 너, 저, 우리, 너희, 저희; the set 인칭 대명사 of
// closed-words.tsv), a closed class of school grammar. With pronouns (이,
// 그, 저) they are the pronouns whose letters with a particle a rule of a
// sentence leaves to the counts (pronounParticled: 나는, 이를).
var personalPronouns = wordSets[setPersonal]

const (
	determinerLabel = "관형사"
	pronounLabel    = "대명사"
)

// kindBehind marks a candidate of a stem that is no word of a table and
// stands behind every word of the word table with its letters: a number
// or a unit read with nothing in its word that tells it (loneNumbers,
// loneUnits). It is no kind of a word (its bit is none of theirs): the word it makes has no kind
// (stepOf), and its preference is the least the word table gives its
// letters (behindPref).
const kindBehind = 1 << 30
