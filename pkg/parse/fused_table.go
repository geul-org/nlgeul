package parse

import (
	"github.com/geul-org/nlgeul/pkg/data"
	"github.com/geul-org/nlgeul/pkg/rule"
)

// Letters that hold two grammar pieces (decision 014-29, the simple
// ones: one candidate, rare inside words, the stem ends before them).
//
// honorLetters hold the honorific 시 and what is fused under it: 셨
// (시+었), 셔 (시+어…), 십 (시+ㅂ…). Wherever such a letter is read as a
// stem's last syllable 시 with a piece fused into it, it is read as
// the honorific too. After a consonant the link vowel 으 stands before
// it (읽으셨다). Their counts are honorCount and euCount (consts.go).
const (
	honorName = "선어말:시"
	euName    = "이음:으"
	linkVowel = '으'
	negName   = "합침:잖"
	negLetter = '잖'
	jiName    = "맺음:지"
	yoName    = "보조사:요"
)

// An auxiliary particle is written onto a linking closing (보지도,
// 먹고는, 조용하게는, 먹어서는, 하면서는; clause 41 of the orthography: a particle after an
// ending is written onto it too; so is a quoting ending: 있다고는,
// 좋다고만; and the linking 다가, 고서 and 려고: 했다가도, 하고서야,
// 가려고는; and 면: 보면은; and, added after them, the linking 지만, 건만,
// 거니, 다면 (ㄴ다면, 는다면), 어다가 and 려다가: 아니지만은, 있었건만은,
// 있거니만, 드려다가는; and the quoting 리라고 and 으리라고: 가리라고는,
// 받으리라고도). The particles are 도, 는, 만, 야 and, added
// after them, 까지, 라도 and 은 (늦게까지, 하면서라도, 보면은), and then
// the range particles 부터 and 조차 (알면서부터, 대해서조차): school
// grammar writes an auxiliary particle after a linking ending as after a
// nominal or an adverb.
// auxClosings are the closings and auxParticles the particles this is
// read for. A pair that is itself a
// closing of the tables (어도, 어야, 고도, 지만) is read as that closing
// only. The lists of names are made from the closings' rows
// (closingNames).
const linkAuxName = "사슬:맺음 뒤 보조사"

var auxClosings = closingNames(Marker{Form: "지"}, Marker{Form: "고"}, Marker{Form: "게"}, Marker{Lead: rule.LeadVowel}, Marker{Form: "서", Lead: rule.LeadVowel}, Marker{Form: "면서", Eu: true}, Marker{Form: "다고"}, Marker{Form: "다고", Lead: rule.JongN}, Marker{Form: "는다고", After: rule.AfterBatchim}, Marker{Form: "라고"}, Marker{Form: "자고"}, Marker{Form: "냐고"}, Marker{Form: "느냐고"}, Marker{Form: "리라고", Eu: true}, Marker{Form: "다가"}, Marker{Form: "고서"}, Marker{Form: "려고", Eu: true}, Marker{Form: "면", Eu: true}, Marker{Form: "지만"}, Marker{Form: "건만"}, Marker{Form: "거니"}, Marker{Form: "다면"}, Marker{Form: "다면", Lead: rule.JongN}, Marker{Form: "는다면", After: rule.AfterBatchim}, Marker{Form: "다가", Lead: rule.LeadVowel}, Marker{Form: "려다가", Eu: true})
var auxParticles = []string{"보조사:도", "보조사:는", "보조사:만", "보조사:야", "보조사:까지", "보조사:라도", "보조사:은", "보조사:부터", "보조사:조차"}

// A particle is written onto the closings that ask or wonder too
// (맞는지를, 좋은지는, 갈지도, 누구인지가, 버티느냐가, 옳으냐에, 하느냐를,
// 옳은가에): the clause they close is used as a nominal
// is. askClosings are those closings, ㄴ지, 는지, 은지, ㄹ지, 을지, 냐,
// 느냐 and 는가, and after them ㄹ는지 and 을는지 (타계했을는지도), and then
// ㄴ가 and 은가, the forms of 는가 an adjective's stem and the copula take
// (온전한가를, 것인가는), and askParticles the forms of the particles read
// right after them: the auxiliary particles of auxParticles and the
// case particles 가, 를, 에 and 와, and, added after them, 의 (저촉되는가의
// 여부, 하는지의 문제), and then the adverbial 로 (가느냐로 갈리다: what
// is asked is what something turns on). More particles may follow as the
// chain's kinds allow (는지에+는).
const askAuxName = "사슬:물음 맺음 뒤 조사"

var askClosings = closingNames(Marker{Form: "지", Lead: rule.JongN}, Marker{Form: "는지"}, Marker{Form: "은지", After: rule.AfterBatchim}, Marker{Form: "지", Lead: rule.JongL}, Marker{Form: "을지", After: rule.AfterBatchim}, Marker{Form: "냐"}, Marker{Form: "느냐"}, Marker{Form: "는가"}, Marker{Form: "는지", Lead: rule.JongL}, Marker{Form: "을는지", After: rule.AfterBatchim}, Marker{Form: "가", Lead: rule.JongN}, Marker{Form: "은가"})
var askParticles = []string{"도", "는", "만", "야", "가", "를", "에", "와", "의", "로"}

// The auxiliary particle 는 is put under the last syllable of a closing
// that ends in a vowel as the final consonant ㄴ (clause 33 of the
// orthography writes a particle shortened onto its word so: 그건, 무언;
// 비해선 for 비해서는, 닫을진 for 닫을지는, 하다간 for 하다가는). It is
// read after the closings 는 is written onto whole (auxClosings,
// askClosings) and written out (는) under the particle's own name
// (underClosings).
const (
	underKey  = '는'
	underName = "보조사:는"
	underText = "(는)"
)

// 죠 is 지요 shortened (the dictionary's -죠), and the 지 may be the last
// syllable of a longer final closing: 어야지 (해야죠 for 해야지요) and
// 라지 (가라죠 for 가라지요). yoClosings are those closings; 죠 at their
// end is read as the closing and the particle 요 written out (요)
// (underYo). The plain 지 with 요 is the closing 죠 of the tables
// (splits).
const (
	yoFused = '죠'
	yoBare  = '지'
	yoText  = "(요)"
)

var yoClosings = closingNames(Marker{Form: "야지", Lead: rule.LeadVowel}, Marker{Form: "라지", Eu: true})

var honorLetters = []rune{'셨', '셔', '십'}

// 겠 right after the closing 어야 is 어야 하겠 with 하 left out
// (가야겠다, 먹어야겠네). mustNames are the candidates of that closing,
// guessName the slot, and mustPart what is written out between them:
// the auxiliary 하, which the slot and the closing after it attach to.
const guessName = "선어말:겠"

var mustNames = closingNames(Marker{Form: "야", Lead: rule.LeadVowel})
var mustPart = split{"(하)", "보조:하"}

// unspelt are the syllables a stem ends in after which an 어 is often
// left out in writing, against the spelling rules (clause 35, note 2:
// 되어 is shortened to 돼, so 되도, 되서, 되야, 되요 and 됬다 stand for
// 돼도, 돼서, 돼야, 돼요 and 됐다). Such a syllable is read as 가, 서,
// 내 and 세 are, with an 어/아 fused in that does not show.
var unspelt = []rune{'되'}

// latinBases are the syllables a piece is taken out of even right
// after a letter that is no Hangul: 하 and 되, which make a predicate
// of the word before them, and 이, the copula's stem (push해, merge된,
// api인데).
var latinBases = []string{"하", "되", "이"}

// negParts is what 잖 is written out as: the closing 지 and the stem
// of 않다, which the closing after it attaches to.
var negParts = []split{{"지", jiName}, {"(않)", "부정:않"}}

// splits are closings of the tables that are written out as their
// pieces: 죠 is 지+요, 십시오 the honorific and ㅂ시오, 세요 the
// honorific, 어 and 요, 더라 the slot 더 and 라. A closing so written
// out is the same candidate as its pieces read one by one, and is sent
// up once.
var splits = map[string][]split{
	"맺음:죠":    {{"지", jiName}, {"(요)", yoName}},
	"맺음:세요":   {{"시", honorName}, {"(어)", vowelName}, {"요", yoName}},
	"맺음:으세요":  {{"으", euName}, {"시", honorName}, {"(어)", vowelName}, {"요", yoName}},
	"맺음:더라":   {{"더", "선어말:더"}, {"라", "맺음:라"}},
	"맺음:십시오":  {{"시", honorName}, {"(ㅂ)시오", "맺음:ㅂ시오"}},
	"맺음:으십시오": {{"으", euName}, {"시", honorName}, {"(ㅂ)시오", "맺음:ㅂ시오"}},
}

// haoSplits are closings of the tables written out as their pieces only
// with a word table (splitsOf): 시오 is the honorific and the 하오체 오,
// whose graph 맺음:오 the index has only then (gatedClosings). Without a
// word table 시오 stays the one closing the tables give.
var haoSplits = map[string][]split{
	"맺음:시오":  {{"시", honorName}, {"오", "맺음:오"}},
	"맺음:으시오": {{"으", euName}, {"시", honorName}, {"오", "맺음:오"}},
}

// contracts are the fused forms whose first word is fixed, a closed
// set: only what is listed is read. A particle put under a pronoun as
// a final consonant is read here for the listed pronouns (누군 here,
// and the one-syllable ones of shortPronouns); under any other nominal
// of the word table it is read by underStems, where the letters as they
// are written are no word of the table. The last three are the dependent
// noun 거 with a particle under it, written onto a modifying closing
// (한건, 하는게, 할걸): they are read only right after such a closing,
// next to the closings and words of the same letters. 내게, 네게 and
// 제게 are the pronoun forms 내, 네 and 제 with the case particle 게,
// which the dictionary gives after these three and with the meaning of
// 에게: it is read under 에게's entry and nowhere else. 다 and 다가
// right after 어디, 여기, 거기 and 저기 are the particle the dictionary
// gives after a few nominals of place as well as after 에 (여기다
// 놓다, 어디다가 두다): they are read under the entries of 에다 and
// 에다가, after these four words only (after any nominal they would
// look the same as the copula's 다). 이젠 is 이제 with the particle 는 put
// under it, listed like 그땐 and 여긴.
// 이걸로, 그걸로 and 저걸로 are 이것, 그것 and 저것 with the particle 으로
// shortened onto them. 데다 and 데다가 are the dependent noun 데 with 에다
// and 에다가 whose 에 is left out (오는 데다), read as 게, 건 and 걸 are,
// only right after a modifying closing. 아냐 is the adjective 아니 with
// the closing 야 (아니야 shortened): the one row whose second piece is a
// closing, not a particle. It makes a predicate tail, and no particle
// follows it (linkOf).
// A fused form that ends in the subject particle (이게, 그게, 저게, 게,
// 누가: stressLabel) takes the auxiliary particle 야 of emphasis right
// after it (그게야 뭐: stressNames), which the kinds of a chain do not
// let follow a case particle written out: after a consonant the letters
// 이야 are the particle 이야 itself, and after a vowel 가야 is read as
// other words are. The dictionary gives 야 after a particle too.
const stressLabel = "주격"

var stressNames = []string{"보조사:야"}

// contractLists are the fused forms as their table gives them, set by
// set (contracts.tsv).
var contractLists = data.Must(loadContracts(data.Must(data.Rows("contracts", 7))))

var contracts = contractLists[setContract]

// nounCopulas are dependent nouns with the copula's stem fused into
// their last vowel: 테 is 터 with 이 (할 테니, 갈 텐데, 할 테야 for
// 터이니, 터인데, 터이야). A closed set, read as 게, 건 and 걸 are:
// only right after a modifying closing, written onto it or apart, next
// to the words of the same letters. The closing after it is one the
// copula takes; the stem 이 leaves its trace in the vowel and is
// written (이).
var nounCopulas = contractLists[setNounCopula]

// shortPronouns are one-syllable pronouns with a particle under them
// (난 = 나+는, 날 = 나+를). The letters are common in other words, so
// they are read only with a word table, next to the words of the same
// letters (전, 날, 절). 내, 네 and 제 are in the same set: 나, 너 and 저
// with the adnominal particle 의 fused (내 말 = 나+의 말, 네 말 = 너+의
// 말, 제 말 = 저+의 말), read
// next to the other words of the same letters (the pronoun form, the
// noun, the verb stem, the interjection); a rule of a sentence
// carries it where it stands alone before a word a modifier may stand
// before (possessiveContractRule).
var shortPronouns = contractLists[setPronoun]

// typoContracts are the forms of the dependent noun 거 with a particle
// under it that are written with 꺼 for 거 (껀 for 건, 껄 for 걸): read
// as 건 and 걸 are, only right after a modifying closing, with the stem
// written wrong (the last column is the letters of it). A closed
// table, read with a word table as 꺼 is (stemMisses). 께 (거 with 이) is
// not in it.
var typoContracts = contractLists[setTypo]

// Auxiliary verbs written onto the 어/아 form of a main verb (clause 47
// of the orthography lets them be). connNames are the candidates of that
// form. The stems read so are those of the closed set of the grammar
// tables (ClosedWords; 지 apart) and, with a word table, auxMore
// (addAux): the boundary before one of them costs nothing, and an 어/아
// that leaves no trace is read right before one. helpers are 지
// (어지다) and 하 (어하다), which are always written onto the main
// verb: they are read as pieces of the same word (지우+(어)+지+(ㄴ)다,
// 예쁘+(어)+하+(ㄴ)다).
var connNames = closingNames(Marker{Lead: rule.LeadVowel})
var auxMore = wordSets[setAuxMore]

// linkNames are the closings of a main verb that an auxiliary verb
// written apart follows, as the rules of a sentence read the word before
// (auxLinkedRule): 어/아/여, whole or fused, and 고 (먹어 보다, 먹고 있다).
var linkNames = closingNames(Marker{Lead: rule.LeadVowel}, Marker{Form: "고"})

// askNames are the question closings after which 보다 is an auxiliary
// adjective, not the main verb (mainUnlinkedRule): -나 보다, -은가/는가 보다
// (a guess) and -을까 보다 (an intention).
var askNames = closingNames(Marker{Form: "나"}, Marker{Form: "가", Lead: rule.JongN}, Marker{Form: "은가"}, Marker{Form: "는가"}, Marker{Form: "까", Lead: rule.JongL}, Marker{Form: "을까"})

// mainKinds are the word table's kinds the stems an auxiliary verb
// shares are read under as main predicates, where it is not the verb: 있
// that tells of being or having is the adjective (mainKindOf).
var mainKinds = map[string]int{"있": kindAdj}
var helpers = map[rune]string{'지': "보조:지", '하': "보조:하"}

// yeoBases are the syllables a stem ends in that take 여 for 어/아 and
// show it in the letters (하여, 해): 하. Such a syllable as it stands in
// the letters is not read with an 어/아 fused into it without a trace.
var yeoBases = []string{"하"}

// copulaBars are the auxiliaries written onto a main predicate's 어/아
// form (helpers) that do not follow the copula's stem: 하 of 어하다
// stands after an adjective's (and some verbs') 어/아 form, never
// after 이어 (학생이어하는 is no candidate). A closed table.
var copulaBars = []string{"보조:하"}
