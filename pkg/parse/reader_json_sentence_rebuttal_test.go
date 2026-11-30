//ff:func feature=parse type=reader control=iteration dimension=1
//ff:what TestReaderJSONSentenceRebuttal — a sentence set down as data with a rule of rebuttal among the index's rules: the rebutted 주격 이 of 학생이 before 되었다 is written behind 보격 이 with its verdict multiplied by 2/(1+forceUngrammatical)-1, its preference as it was and its lambda lowered by Lambda times the log10 of that, and every candidate is still written
package parse

import (
	"math"
	"testing"
)

func TestReaderJSONSentenceRebuttal(t *testing.T) {
	r := streamReader(t, "words-sentence.tsv")
	r.ix.sentence = nil
	plain := r.JSONSentence("학생이 되었다", 0)
	r.ix.sentence = []sentenceRule{subjectRebuttalRule()}
	d := r.JSONSentence("학생이 되었다", 0)
	was, now := plain.Segments[0].Words[0].Candidates, d.Segments[0].Words[0].Candidates
	subj := -1
	for i, c := range now {
		if len(c.Parts) == 2 && c.Parts[1].Name != nil && *c.Parts[1].Name == "ko:주격:이" {
			subj = i
		}
	}
	if len(now) != len(was) || len(was) < 2 || subj < 1 || now[0].Parts[1].Name == nil || *now[0].Parts[1].Name != "ko:보격:이" || *was[0].Parts[1].Name != "ko:주격:이" {
		t.Fatal(was, now)
	}
	if !almost(now[subj].Verdict, was[0].Verdict*(2/(1+forceUngrammatical)-1)) || now[subj].Pref != was[0].Pref || now[subj].Lambda == nil || !almost(*now[subj].Lambda, *was[0].Lambda+Lambda*math.Log10(2/(1+forceUngrammatical)-1)) {
		t.Fatal(now[subj], was[0])
	}
}
