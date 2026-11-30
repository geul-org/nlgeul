//ff:func feature=parse type=reader control=sequence
//ff:what addOrderSuffix — with a word table, the suffix 째 read right after a nominal of the table with no number written onto it (석 단째: 단[ko:열쇠:체언]+째[ko:차례:째]): a particle in the place of a suffix in chains, named as the 째 after a number is (orderName), whose word before must pass the graph of a suffix (suffixGate: a nominal of the table, lowered where it makes a word of the table with 째, so 번째, 달째 and 통째 stand first as the table's words)
package parse

import "github.com/geul-org/nlgeul/pkg/rule"

// The dictionary's suffix -째 is written onto a numeral or a noun that
// is counted by (사흘째, 두 잔째); after a number, or a number and its
// unit, the pieces after a number read it (addNumbers: 3번째). Here the
// number stands in the word before, or there is none, and the word 째 is
// written onto is a nominal. It has the one name 차례:째 whatever it
// means (the 째 of 그릇째 too), as a suffix of nounSuffixes has one name.
// Particles and the copula follow it (단째+에).
func (ix *index) addOrderSuffix() {
	ix.add(&entry{name: orderName, form: "째", class: classParticle, slot: rule.LinkSuffix, gate: ix.suffixGate})
}
