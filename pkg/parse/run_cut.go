//ff:func feature=parse type=reader control=sequence
//ff:what runCut — where a run of Latin letters and digits is cut in two: a run of digits and a Latin unit at the unit (unitCut: 20ms), or a run of Latin letters and then digits before a unit written in Hangul at the digits (digitCut: box12개); 0 and false for a run that is cut by neither
package parse

func runCut(s []rune, r [2]int) (int, bool) {
	if cut, ok := unitCut(s, r); ok {
		return cut, true
	}
	return digitCut(s, r)
}
