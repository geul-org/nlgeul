//ff:func feature=parse type=reader control=sequence
//ff:what MissOf — one line of the misses table (the written form and its reading) as a reader takes it, for other packages that check a line before it goes into the table: an error for a line the reader stops at, else how many pieces the reading has and whether the reader puts it in as a candidate, and why not
package parse

// It reads the line as the table held in the program is read when the
// program starts (missLineOf): a line it errs on would stop the program.
func MissOf(wrong, reading string) (Miss, error) {
	m, err := missLineOf(wrong, reading)
	if err != nil {
		return Miss{}, err
	}
	return Miss{Pieces: m.pieces, Read: m.stem || m.closing, Why: m.why}, nil
}
