//ff:func feature=parse type=reader control=iteration dimension=1
//ff:what ticked — the candidates of a backtick of a span of code read as a sign of a pair (worded), for every way the signs before it may stand open: the opening backtick opens one deeper than what stands open, the closing one closes as deep as the nearest backtick that stands open and with it what was opened after that (at depth 0, the way left as it was, when a sign between them closed the backtick away); each depth once, the ways the signs stand open after it, never the letter alone and no trace line: that the backticks are a pair is what this reading of the span is, so no graph judges it
package parse

import "strings"

func (c *cutter) ticked(i int) ([]pairing, bool, []string, []string) {
	var reads []pairWay
	for _, way := range c.open {
		stack := []rune(way)
		at := strings.LastIndex(way, string(c.r[i]))
		if at >= 0 {
			at = len([]rune(way[:at]))
		}
		reads = append(reads, tickWay(c.ticks[i], stack, at, c.r[i]))
	}
	candidates, open := byVerdict(reads)
	return candidates, false, open, nil
}
