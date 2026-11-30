//ff:func feature=parse type=rule control=iteration dimension=1
//ff:what TestRestored — a dropped ㅡ put back where the vowel follows the syllable before it (따라, 치러, 써, 바빠) stands; it does not for a stem the table gives as 르 or 러 irregular (모라, 이러), but does where the letters are read as the changed form of another 르 stem though the table lists them as a 르 stem too (몰라 = 모르 → 몰르+아 beside a row 몰르, which itself keeps its ㅡ, end to end too), for the wrong vowel (따러) and for 아 after a stem of one syllable (싸, also after a boundary); a piece taken out of a syllable right after a Latin letter or digit inside the stem does not stand (api과, v2과), but 하, 되 and 이 (push해, merge된, api인데), a stem of one syllable after a boundary, a Hangul stem and a tail with nothing fused do; end to end the live ones are read and the dead ones are not, api과 has no api고+(아) and push해 keeps push하+(여) without a word table, while with one the whole new word push하 stands over the place where the script changes right before the syllable a piece is fused into, whose two sides read as a run and as 하+(여) (crossesChange), and push │ 하+(여) stands instead; the graph is told whether the syllable stands in the letters as it is: 하 right before the tail's start stays 하 (말하, no 말하+아) and is not put back, while 해 is, and a syllable of any other stem (가, 서) is put back either way; end to end 하지는, 말하지는 and 하서 have no 하+(아) candidate while 해, 해서, 가서 , 했다 and 가 keep theirs, with and without a word table
package parse

import (
	"strings"
	"testing"
)

func TestRestored(t *testing.T) {
	ws := wordsScan("따라", layerCost)
	if !ws.restored(0, tail{start: 2, base: '르'}) {
		t.Fatal("따라 = 따르+아: 아 after ㅏ")
	}
	if !ws.restored(0, tail{start: 2}) || !ws.restored(0, tail{start: 2, base: '라'}) {
		t.Fatal("a tail with no restored ㅡ")
	}
	if wordsScan("따러", layerCost).restored(0, tail{start: 2, base: '르'}) {
		t.Fatal("따러 as 따르+어: 어 after ㅏ")
	}
	if !wordsScan("치러", layerCost).restored(0, tail{start: 2, base: '르'}) || !wordsScan("바빠", layerCost).restored(0, tail{start: 2, base: '쁘'}) {
		t.Fatal("치르+어, 바쁘+아")
	}
	if wordsScan("모라", layerCost).restored(0, tail{start: 2, base: '르'}) || !scanOf("모라").restored(0, tail{start: 2, base: '르'}) {
		t.Fatal("모르 is 르 irregular in the table: no 모르+아; without a word table nothing tells it")
	}
	reo := wordsScan("이러", layerCost)
	reo.ix.lex["이르"] = word{kinds: kindVerb, count: 50, by: [8]int{0, 50}, irr: irrReo}
	if reo.restored(0, tail{start: 2, base: '르'}) {
		t.Fatal("a stem the table gives as 러 irregular")
	}
	reu := wordsScan("몰라", layerCost)
	reu.ix.lex["몰르"] = word{kinds: kindVerb, count: 9, by: [8]int{0, 9}, irr: irrReu}
	if reu.restored(0, tail{start: 2, base: '르'}) || reu.restored(0, tail{start: 2, base: '르', shown: "모르", wrote: "몰르"}) {
		t.Fatal("몰르 as a 르 irregular stem of the table keeps its ㅡ, read as itself or as the letters of a wrong form")
	}
	if !reu.restored(0, tail{start: 2, base: '르', shown: "모르"}) {
		t.Fatal("몰라 read as the changed form of 모르: the change drops the ㅡ whatever the table says of 몰르")
	}
	if wordsScan("싸", layerCost).restored(0, tail{start: 1, base: '쓰'}) || !wordsScan("써", layerCost).restored(0, tail{start: 1, base: '쓰'}) {
		t.Fatal("a stem of one syllable takes 어 only")
	}
	if !wordsScan("곰써", layerCost).restored(1, tail{start: 2, base: '쓰'}) || wordsScan("곰싸", layerCost).restored(1, tail{start: 2, base: '쓰'}) {
		t.Fatal("a stem of one syllable after a boundary")
	}
	if !wordsScan("모로", layerCost).restored(0, tail{start: 2, base: '르'}) {
		t.Fatal("a syllable not written with ㅏ or ㅓ")
	}

	if scanOf("api과").restored(0, tail{start: 4, base: '고'}) || scanOf("v2과").restored(0, tail{start: 3, base: '고'}) {
		t.Fatal("a piece out of a syllable right after a Latin letter or a digit")
	}
	if !scanOf("push해").restored(0, tail{start: 5, base: '하'}) || !scanOf("merge된").restored(0, tail{start: 6, base: '되'}) || !scanOf("api인데").restored(0, tail{start: 4, base: '이'}) {
		t.Fatal("하, 되 and 이 are taken apart after a Latin letter too")
	}
	if !scanOf("api과").restored(3, tail{start: 4, base: '고'}) {
		t.Fatal("a stem of one syllable after a boundary")
	}
	if !scanOf("사과").restored(0, tail{start: 2, base: '고'}) {
		t.Fatal("a Hangul stem")
	}
	if !scanOf("api과").restored(0, tail{start: 4}) {
		t.Fatal("nothing fused")
	}

	if scanOf("말하").restored(0, tail{start: 2, base: '하'}) || scanOf("하").restored(0, tail{start: 1, base: '하'}) || scanOf("push하").restored(0, tail{start: 5, base: '하'}) {
		t.Fatal("하 in the letters hides no 어/아 that left no trace")
	}
	if !scanOf("말해").restored(0, tail{start: 2, base: '하'}) || !scanOf("해").restored(0, tail{start: 1, base: '하'}) {
		t.Fatal("해 holds 하+여: the piece left its trace")
	}
	if !scanOf("가").restored(0, tail{start: 1, base: '가'}) || !scanOf("일서").restored(0, tail{start: 2, base: '서'}) {
		t.Fatal("a syllable of another stem is put back whether or not it stands as it is")
	}

	r, _ := New(Options{Words: "testdata/words.tsv"})
	r.ix.lex["따르"] = word{kinds: kindVerb, count: 50, by: [8]int{0, 50}}
	r.ix.lex["치르"] = word{kinds: kindVerb, count: 50, by: [8]int{0, 50}}
	r.ix.lex["쓰"] = word{kinds: kindVerb, count: 50, by: [8]int{0, 50}}
	r.ix.lex["바쁘"] = word{kinds: kindAdj, count: 50, by: [8]int{0, 0, 50}}
	for in, want := range map[string]string{"따라": "따르[ko:열쇠:동사]+(아)", "치러": "치르[ko:열쇠:동사]+(어)", "써": "쓰[ko:열쇠:동사]+(어)", "바빠": "바쁘[ko:열쇠:형용사]+(아)"} {
		if got := streamText(r, in); !strings.Contains(got, want) {
			t.Errorf("%s: no %s\n%s", in, want, got)
		}
	}
	lexed2, _ := New(Options{Words: "testdata/words.tsv"})
	lexed2.ix.lex["몰르"] = word{kinds: kindVerb, count: 9, by: [8]int{0, 9}, irr: irrReu}
	if got := streamText(lexed2, "몰라"); !strings.Contains(got, "모르[ko:열쇠:동사]+(아)[ko:맺음:어(합침)]") || strings.Contains(got, "몰르[") {
		t.Errorf("몰라 with 몰르 as a 르 irregular row of the table: 모르+(아) stands, 몰르+(아) does not\n%s", got)
	}
	for in, dead := range map[string]string{"모라": "모르[", "따러": "따르[", "싸": "쓰["} {
		if got := streamText(r, in); strings.Contains(got, dead) {
			t.Errorf("%s: a dropped ㅡ put back where the stem does not drop it\n%s", in, got)
		}
	}
	for _, c := range []struct {
		opt        Options
		push, gone string
	}{
		{Options{}, "push하[ko:추정:용언]+(여)[ko:맺음:어(합침)]", ""},
		{Options{Words: "testdata/words.tsv"}, "\n하[ko:열쇠:동사]+(여)[ko:맺음:어(합침)]\n", "push하"},
	} {
		r, _ := New(c.opt)
		if got := streamText(r, "api과"); strings.Contains(got, "api고+(아)") || !strings.Contains(got, "api[:열:영숫자]+과[ko:부사격:과]") {
			t.Errorf("api과 (%q)\n%s", c.opt.Words, got)
		}
		if got := streamText(r, "push해"); !strings.Contains(got, c.push) || c.gone != "" && strings.Contains(got, c.gone) {
			t.Errorf("push해 (%q)\n%s", c.opt.Words, got)
		}
	}
	plain, _ := New(Options{})
	lexed, _ := New(Options{Words: "testdata/words.tsv"})
	for _, c := range []struct {
		in, want string
		dead     bool
	}{
		{"하지는", "(아)", true}, {"말하지는", "(아)", true}, {"하서", "(아)", true},
		{"해", "하[ko:추정:용언]+(여)[ko:맺음:어(합침)]", false}, {"해서", "하[ko:추정:용언]+(여)서[ko:맺음:어서(합침)]", false}, {"했다", "하[ko:추정:용언]+(였)[ko:선어말:ㅆ]+다[ko:맺음:다]", false},
		{"가서", "가[ko:추정:용언]+(아)서[ko:맺음:어서(합침)]", false}, {"가", "가[ko:추정:용언]+(아)[ko:맺음:어(합침)]", false},
	} {
		got, withTable := streamText(plain, c.in), streamText(lexed, c.in)
		wantTable := c.want
		if !c.dead {
			wantTable = strings.Replace(c.want, "[ko:추정:용언]+(", "[ko:열쇠:동사]+(", 1)
		}
		if strings.Contains(got, c.want) == c.dead || strings.Contains(withTable, wantTable) == c.dead {
			t.Errorf("%s: 하 holds no 어/아 that leaves no trace, 해 and any other stem keep theirs (dead: %v)\n%s\n%s", c.in, c.dead, got, withTable)
		}
	}
	bare, _ := New(Options{})
	if got := streamText(bare, "api과"); !strings.Contains(got, "api[:열:영숫자] 고[ko:추정:용언]+(아)[ko:맺음:어(합침)]") {
		t.Fatal("a stem of one syllable after the boundary where the script changes\n" + got)
	}
	if got := streamText(bare, "따라"); !strings.Contains(got, "따르[ko:추정:용언]+(아)[ko:맺음:어(합침)]") {
		t.Fatal("without a word table 따르+(아) stands\n" + got)
	}
	if got := streamText(bare, "싸 써"); strings.Contains(got, "쓰+(아)") || !strings.Contains(got, "쓰[ko:추정:용언]+(어)[ko:맺음:어(합침)]") {
		t.Fatal("without a word table too a stem of one syllable takes 어 only\n" + got)
	}
}
