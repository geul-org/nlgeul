//ff:func feature=parse type=reader control=iteration dimension=1
//ff:what emphKept — the chains before a particle that it may be read after: for a particle of emphAfter only those whose last piece is one of the particles listed for it (를 of emphasis, emphObjName, after 에, 으로 and 로; 고 of anyName after 에, 에서, 에게 and 한테), for any other particle all of them
package parse

import "slices"

func emphKept(e *entry, tails []tail) []tail {
	after, ok := emphAfter[e.name]
	if !ok {
		return tails
	}
	var out []tail
	for _, t := range tails {
		if slices.Contains(after, t.pieces[len(t.pieces)-1].names) {
			out = append(out, t)
		}
	}
	return out
}
