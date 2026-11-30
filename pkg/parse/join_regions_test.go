//ff:func feature=parse type=helper control=iteration dimension=1
//ff:what TestJoinRegions — two readings of the same letters as one region: the ways of both together (1 + 2), by lambda when the region does not lean (the one node first, then the words' ways), and with the best way of the words first and the one node second when it leans, the rest by lambda; a way that crosses from one reading to the other is none; the first reading alone when the other is nil; after a lift the order begins anew, the node kept back again
package parse

import "testing"

func TestJoinRegions(t *testing.T) {
	code, parts := twoRegions()
	if got := joinRegions(code, nil, true); got != code {
		t.Fatal("no second reading")
	}
	rg := joinRegions(code, chainRegions(parts), false)
	if rg.span != (Span{0, 5}) || len(rg.nodes) != 5 || rg.ways.Int64() != 3 || rg.late != nil {
		t.Fatal(rg.span, len(rg.nodes), rg.ways)
	}
	var lines []string
	for seg, ok := rg.deal(); ok; seg, ok = rg.deal() {
		lines = append(lines, segmentLine(seg))
	}
	if len(lines) != 3 || lines[0] != "가나다라마[0-5]" || lines[1] != "가나[0-2] 다라마[2-5]" || lines[2] != "가[0-1] 나[1-2] 다라마[2-5]" {
		t.Fatal(lines)
	}
	if rg.member([]Span{{0, 2}, {2, 5}}) != true || rg.member([]Span{{0, 5}}) != true || rg.member([]Span{{0, 1}, {1, 5}}) || rg.member([]Span{{0, 2}}) {
		t.Fatal("the ways of either reading, and no other")
	}
	code, parts = twoRegions()
	rg = joinRegions(code, chainRegions(parts), true)
	if len(rg.late) != 1 || rg.late[0] != 0 || len(rg.front.items) != 2 {
		t.Fatal(rg.late, len(rg.front.items))
	}
	first, _ := rg.peek()
	second, _ := rg.deal()
	third, _ := rg.deal()
	fourth, _ := rg.deal()
	if segmentLine(first) != "가나[0-2] 다라마[2-5]" || first.Lambda != -5 || segmentLine(second) != segmentLine(first) || second.Rank != 1 {
		t.Fatal(segmentLine(first), first.Lambda, segmentLine(second))
	}
	if segmentLine(third) != "가나다라마[0-5]" || third.Rank != 2 || third.Lambda != -1 || third.Ways.Int64() != 3 || segmentLine(fourth) != "가[0-1] 나[1-2] 다라마[2-5]" || fourth.Rank != 3 {
		t.Fatal(segmentLine(third), third.Rank, third.Lambda, segmentLine(fourth))
	}
	if _, ok := rg.deal(); ok {
		t.Fatal("none is left")
	}
	rg.lift([]lift{{span: Span{0, 5}, word: "z", add: 1}})
	if again, _ := rg.deal(); segmentLine(again) != "가나[0-2] 다라마[2-5]" || rg.freed {
		t.Fatal("after a lift the node is kept back again", segmentLine(again))
	}
	if again, _ := rg.deal(); segmentLine(again) != "가나다라마[0-5]" || again.Lambda != 0 || !rg.freed {
		t.Fatal("the lifted node comes second", segmentLine(again), again.Lambda)
	}
}
