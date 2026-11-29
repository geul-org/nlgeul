//ff:func feature=parse type=reader control=iteration dimension=1
//ff:what closesPair — may the sign of a pair at a unit's head close a pair that stands open before it: one of its candidates is a closing at a depth of 1 or more that its place does not speak against (a closing with none of its kind open stands, right after a digit, at depth 0; a closing of a mark of another shape is lowered there: mateShutGraph)
package parse

func closesPair(candidates []pairing) bool {
	for _, c := range candidates {
		if c.name == shutName && c.depth > 0 && c.verdict >= 1 {
			return true
		}
	}
	return false
}
