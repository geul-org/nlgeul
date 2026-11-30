//ff:type feature=parse type=model
//ff:what stemMiss — a stem written wrong as the misses table gives it: the written form, the right form and the kind the reading names (a kind of kindOrder)
package parse

type stemMiss struct {
	wrong string
	right string
	kind  int
}
