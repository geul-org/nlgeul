//ff:func feature=parse type=helper control=selection
//ff:what tickWay — one reading of a backtick read as a sign of a pair in one way the signs before it stand open: an opening one deeper than what stands open, with the backtick open after it; a closing as deep as the backtick at place at of the way, with it and what was opened after it closed; a closing at depth 0 with the way left as it was when no backtick stands open in the way (at below 0)
package parse

func tickWay(name string, stack []rune, at int, sign rune) pairWay {
	switch {
	case name == openName:
		return pairWay{pairing{openName, len(stack) + 1, 1}, string(stack) + string(sign)}
	case at >= 0:
		return pairWay{pairing{shutName, at + 1, 1}, string(stack[:at])}
	}
	return pairWay{pairing{shutName, 0, 1}, string(stack)}
}
