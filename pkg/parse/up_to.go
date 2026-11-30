//ff:func feature=parse type=helper control=iteration dimension=1
//ff:what upTo — the stretches of the other reading of a span of code that lie before a place in the letters of the span's unit, when the last of them ends just there (the two readings then cover the same letters); nil when none does (they cannot be joined)
package parse

func upTo(stretches []otherStretch, limit int) []otherStretch {
	for i, o := range stretches {
		if o.at+len([]rune(o.st.contest.Text)) == limit {
			return stretches[:i+1]
		}
	}
	return nil
}
