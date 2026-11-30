//ff:func feature=parse type=helper control=iteration dimension=1
//ff:what otherRegions — the regions of the other reading of a stretch (a span of code read as words between two backticks), one for each of its stretches at its place in the sentence: each with the unit of the stretch's own contest, glued as it was laid (the first as the stretch itself is)
package parse

func (st unitStretch) otherRegions(c Contest, at int) []*region {
	out := make([]*region, 0, len(st.others))
	for i, o := range st.others {
		oc := o.st.contest
		oc.Unit, oc.Glued = c.Unit, o.glued
		if i == 0 {
			oc.Glued = c.Glued
		}
		out = append(out, o.st.single(oc, at+o.at))
	}
	return out
}
