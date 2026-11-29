package parse

import "github.com/geul-org/nlgeul/pkg/rule"

// The particles 는 and 를 are put under the last syllable of a word that
// ends in a vowel as the final consonants ㄴ and ㄹ (clause 33 of the
// orthography writes a particle shortened onto its word so: 그건, 무얼;
// 아버질 for 아버지를, 얘긴 for 얘기는). The fused forms of the table of
// contracts list a few words (여긴, 우린, 뭘, and the one-syllable
// pronouns); with a word table the same reading is made under any
// nominal of the table that ends in a vowel (underStems): the particle
// is written out, (는) or (를), under its own name, after the stem as it
// was before the consonant was put under it. The letters as they are
// written must not be a word of the word table themselves (산 is no 사
// with 는, 시간 no 시가 with 는: a word that is listed stands first, and
// such a form is read only where the table of contracts lists it, and
// so is a form that table lists: 건, 껀), nor
// a predicate's stem of the table with the consonant as its modifying
// closing (배운 is 배우+ㄴ, not the noun 배우 with 는), and
// nothing but the end of the unit follows the particle. A form no table
// lists is a weaker reading than a listed one: the consonant may be the
// word's own (a new word: 머플) or the letters two words (달 간), so the
// claim is rebutted at the force forceUnder.
//
// underStemNames gives, for each final consonant, the name of the
// particle it is read as; the last letter of the name is the particle's
// key and form. underStemName names the graph of the piece and
// underStemGate the graph the word before it must pass.
const (
	underStemName = "줄임:체언 밑 조사"
	underStemGate = "앞말:체언(받침으로 준 조사 앞)"
)

// forceUnder is the force of that rebuttal: that of the rebuttal against
// a dropped copula stem before a modifying closing (forceDropAdn), the
// other reading of a nominal with nothing but a final consonant under
// its last syllable (목소린 = 목소리+(이)+(ㄴ)).
const forceUnder = forceDropAdn

var underStemNames = map[int]string{rule.JongN: "보조사:는", rule.JongL: "목적격:를"}
