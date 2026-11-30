//ff:func feature=parse type=helper control=iteration dimension=1
//ff:what chainMember — is a line of spans a way of cutting regions that stand one after another: the spans that lie in each region, taken in order, are a way of cutting that region, and none is left over
package parse

func chainMember(parts []*region, spans []Span) bool {
	for _, p := range parts {
		n := 0
		for n < len(spans) && spans[n].End <= p.span.End {
			n++
		}
		if !p.member(spans[:n]) {
			return false
		}
		spans = spans[n:]
	}
	return len(spans) == 0
}
