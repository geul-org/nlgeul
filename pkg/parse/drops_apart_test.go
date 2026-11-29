//ff:func feature=parse type=reader control=iteration dimension=1
//ff:what TestDropsApart — a tail that covers a unit from its first letter is read after the copula's dropped stem only in a scan that attaches, before a quoting closing of droppableNew (라는, 라): not in a scan that does not attach, not for a tail that starts later or has a piece fused into a stem, and not before another closing (다, 면)
package parse

import "testing"

func TestDropsApart(t *testing.T) {
	sc := wordsScan("라는", layerCost)
	quote := tail{pieces: []piece{{text: "라는", names: "꾸밈:라는"}}, close: &entry{name: "꾸밈:라는"}}
	if sc.dropsApart(quote) {
		t.Fatal("a scan that does not attach")
	}
	sc.attach = true
	if !sc.dropsApart(quote) || !sc.dropsApart(tail{pieces: []piece{{text: "라", names: "맺음:라"}}, close: &entry{name: "맺음:라"}}) {
		t.Fatal("라는 and 라 at the head of a unit that attaches")
	}
	later, fused := quote, quote
	later.start, fused.base = 1, '라'
	if sc.dropsApart(later) || sc.dropsApart(fused) {
		t.Fatal("a tail that starts later, a fused piece")
	}
	for _, name := range []string{"맺음:다", "맺음:면", "맺음:네"} {
		if sc.dropsApart(tail{pieces: []piece{{text: "다", names: name}}, close: &entry{name: name}}) {
			t.Error(name)
		}
	}
}
