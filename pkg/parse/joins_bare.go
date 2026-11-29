//ff:func feature=parse type=reader control=sequence
//ff:what joinsBare — whether the sign from q to j is one hyphen and the candidate before it ends in a word with no marker (a stem alone: 서울 of 서울-부산행): a hyphen written onto a bare word joins it to the next word and is no dash, which parts two stretches of a sentence (the word before a dash ends as a word of a sentence does, in a particle or a closing: 그는-나에게는, 갔다-왔다); a run of hyphens and any other sign are not asked
package parse

func (sc *scan) joinsBare(q, j int, p *path) bool {
	return j == q+1 && sc.s[q] == '-' && len(p.last.word.Parts) < 2
}
