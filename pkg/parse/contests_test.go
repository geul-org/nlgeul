//ff:func feature=parse type=reader control=sequence
//ff:what TestContests — a unit is cut only where all its candidates agree: 아버지가방에들어가신다, where some candidates put no boundary after 에, is one stretch holding every candidate (none dropped for a limit), best first (the best one named, the whole-word new candidate among them); 고양이가마당에서물을마신다, where some candidate puts no boundary after 에서, is one stretch too, and holds the right candidate of it; 다음으로써 is one contest
package parse

import "testing"

func TestContests(t *testing.T) {
	sc := scanOf("아버지가방에들어가신다")
	paths := sc.search()
	got := sc.contests(paths)
	best := "아버지[ko:추정:체언]+가[ko:주격:가] 방[ko:추정:체언]+에[ko:부사격:에] 들어[ko:추정:체언]+가[ko:주격:가] 신[ko:추정:용언]+다[ko:맺음:다]"
	whole := "아버지[ko:추정:체언]+가[ko:주격:가] 방에[ko:추정:체언]+들[ko:접미:들] 어가신[ko:추정:용언]+다[ko:맺음:다]"
	if len(got) != 1 || got[0].Text != "아버지가방에들어가신다" || len(paths) < 8 || len(got[0].Branches) != len(paths) || got[0].Branches[0].String() != best || !hasBranch(got[0].Branches, whole) || !branchesInOrder(got[0].Branches) {
		t.Fatalf("%+v", got)
	}
	cut := scanOf("고양이가마당에서물을마신다")
	parts := cut.contests(cut.search())
	right := "고양이[ko:추정:체언]+가[ko:주격:가] 마당[ko:추정:체언]+에서[ko:주격:에서] 물[ko:추정:체언]+을[ko:목적격:을] 마신[ko:추정:용언]+다[ko:맺음:다]"
	if len(parts) != 1 || parts[0].Text != "고양이가마당에서물을마신다" || len(parts[0].Branches) < 4 || !hasBranch(parts[0].Branches, right) || !branchesInOrder(parts[0].Branches) {
		t.Fatalf("%+v", parts)
	}
	contest := scanOf("다음으로써")
	if b := contest.contests(contest.search()); len(b) != 1 || len(b[0].Branches) < 2 {
		t.Fatalf("%+v", b)
	}
}
