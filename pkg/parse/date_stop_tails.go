//ff:func feature=parse type=reader control=sequence
//ff:what dateStopTails — the tail of no piece that ends at j and names its stem, when a date written with full stops ends at j with its last full stop (dateStop: 2005.3.1., 2013.10.): the stem is those letters and nothing else (only), read as the date (label); a particle chain is joined onto it as onto the full stop right after a number (chains, numberStop: 2005.3.1.부터), and with no piece it is the date as a word of its own (dateWords); nothing where no such date ends
package parse

func (sc *scan) dateStopTails(j int) []tail {
	b := dateStopStart(sc.s, j)
	if b < 0 || len(sc.dateStop(b, j)) == 0 {
		return nil
	}
	return []tail{{start: j, only: string(sc.s[b:j]), label: dateName}}
}
