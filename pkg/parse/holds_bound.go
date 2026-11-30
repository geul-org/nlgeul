//ff:func feature=parse type=helper control=sequence
//ff:what holdsBound — may a fused form of the dependent noun 거 (게, 건, 걸) stand right after a word besides a modifying closing: the word is a nominal of the word table with no marker (우리+거+(는): the thing that belongs to it, 우리 것은)
package parse

func holdsBound(e step) bool {
	return e.kind == kindNominal && len(e.word.Parts) == 1
}
