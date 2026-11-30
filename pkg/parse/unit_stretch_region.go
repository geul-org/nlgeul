//ff:func feature=parse type=helper control=sequence
//ff:what region — the region of a stretch of a unit at a place of the sentence: the stretch read one way (single), and for a span of code that is also read as words between two backticks that open and close (others) the region of both readings (joinRegions: the regions of the other reading one after another, chainRegions), leaning to the words when the stretch does; c is the stretch's contest with the unit and Glued filled in
package parse

func (st unitStretch) region(c Contest, at int) *region {
	rg := st.single(c, at)
	if len(st.others) == 0 {
		return rg
	}
	return joinRegions(rg, chainRegions(st.otherRegions(c, at)), st.leans)
}
