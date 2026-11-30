//ff:func feature=parse type=reader control=iteration dimension=1
//ff:what linkedSuffixes — the names of the suffixes read after a nominal that particles follow (their place in chains is rule.LinkSuffix, not that of a suffix that ends its word), in the order given: the copula stands after these too
package parse

import "github.com/geul-org/nlgeul/pkg/rule"

func linkedSuffixes(suffixes []entry) []string {
	var out []string
	for _, e := range suffixes {
		if e.slot == rule.LinkSuffix {
			out = append(out, e.name)
		}
	}
	return out
}
