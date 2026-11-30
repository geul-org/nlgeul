//ff:func feature=parse type=reader control=iteration dimension=1
//ff:what TestReaderStreamNounOver — 여 (more than) is read after a nominal of the word table with no number written onto it (두 달여: 달[ko:열쇠:체언]+여[ko:접미:여]), with a particle after it too; behind the whole word where the nominal and 여 are a word of the table (기여 stays first), and not with no word table; after a number and its unit it is read as before (3달여 with no table)
package parse

import (
	"strings"
	"testing"
)

func TestReaderStreamNounOver(t *testing.T) {
	with := streamReader(t, "words-number-inside.tsv")
	without := streamReader(t, "")
	cases := []struct {
		sentence, has string
		over          bool
	}{
		{"두 달여 만에", "달[ko:열쇠:체언]+여[ko:접미:여]\n", true},
		{"두 달여를 걸렸다", "달[ko:열쇠:체언]+여[ko:접미:여]+를[ko:목적격:를]\n", true},
		{"그대여", "\n그대[ko:열쇠:체언]+여[ko:접미:여]\n", true},
		{"기여", "\n기[ko:열쇠:체언]+여[ko:접미:여]\n", true},
	}
	for _, c := range cases {
		all := streamText(with, c.sentence)
		if !strings.Contains(all, c.has) || strings.Contains(all, "[ko:접미:여]") != c.over {
			t.Errorf("%s: want %q, 접미:여 %v in\n%s", c.sentence, c.has, c.over, all)
		}
		if bare := streamText(without, c.sentence); strings.Contains(bare, "[ko:접미:여]") {
			t.Errorf("%s: 접미:여 read with no word table:\n%s", c.sentence, bare)
		}
	}
	if first := bestLines(with, "기여"); len(first) != 1 || first[0] != "기여[ko:열쇠:체언]" {
		t.Fatal("기여, a word of the table, stands first", first)
	}
	if all := streamText(without, "5분여"); !strings.Contains(all, "5[:수:십진]+분[ko:단위:분]+여[ko:접미:여]") {
		t.Fatal("after a number and its unit", all)
	}
}
