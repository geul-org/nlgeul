//ff:func feature=parse type=reader control=iteration dimension=1
//ff:what TestSpacingAlready — the rules of articles 41 and 47 and 43 find boundaries the search already makes: 마당에서놀았다 and 읽어보았다 have the same candidates with every rule on as off (마당+에서 놀+았+다, 읽+어 보+았+다 are in both), and 고양이세마리 has 세 마리 in both and two candidates more with article 43 on (고양이세 before 마리 the noun, and before 마리 the unit read with no number written onto it) (with every rule on 양 and 이 are titles and more are made)
package parse

import "testing"

func TestSpacingAlready(t *testing.T) {
	off, all := spacingReader(t, "words-spacing.tsv"), spacingReader(t, "words-spacing.tsv", SpacingArticles...)
	for in, line := range map[string]string{
		"마당에서놀았다": "마당[ko:열쇠:체언]+에서[ko:부사격:에서] 놀[ko:열쇠:동사]+았[ko:선어말:았]+다[ko:맺음:다]",
		"읽어보았다":   "읽[ko:열쇠:동사]+어[ko:맺음:어] 보[ko:열쇠:동사]+았[ko:선어말:았]+다[ko:맺음:다]",
	} {
		if !branchLines(off, in)[line] || len(branchLines(off, in)) != len(branchLines(all, in)) {
			t.Fatal(in, len(branchLines(off, in)), len(branchLines(all, in)))
		}
	}
	const line = "고양이[ko:열쇠:체언] 세[ko:열쇠:관형사] 마리[ko:열쇠:체언]"
	unit := spacingReader(t, "words-spacing.tsv", "43")
	was, now := branchLines(off, "고양이세마리"), branchLines(unit, "고양이세마리")
	if !was[line] || !now[line] || !now["고양이세[ko:추정:체언] 마리[ko:열쇠:체언]"] || !now["고양이세[ko:추정:체언] 마리[ko:단위:마리]"] || len(now) != len(was)+2 {
		t.Fatal(len(was), len(now))
	}
}
