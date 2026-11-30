//ff:func feature=parse type=helper control=sequence
//ff:what twoRegions — two readings of five letters made by hand, each a region or regions of its own: one node of all five (-1), and the same letters as two regions one after the other, [0-2] cut as [0-2] (-2) or [0-1][1-2] (-1.5 each), and [2-5] cut as [2-5] (-3) alone
package parse

func twoRegions() (*region, []*region) {
	code := newRegion(Contest{Unit: 1, Text: "가나다라마"}, 0, []cut{streamCut([]Span{{0, 5}}, []string{"z"}, []float64{-1})})
	head := newRegion(Contest{Unit: 1, Text: "가나"}, 0, []cut{
		streamCut([]Span{{0, 2}}, []string{"a"}, []float64{-2}),
		streamCut([]Span{{0, 1}, {1, 2}}, []string{"b", "c"}, []float64{-1.5, -1.5}),
	})
	tail := newRegion(Contest{Unit: 1, Glued: true, Text: "다라마"}, 2, []cut{streamCut([]Span{{2, 5}}, []string{"d"}, []float64{-3})})
	return code, []*region{head, tail}
}
