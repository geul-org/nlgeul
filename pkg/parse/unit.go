//ff:type feature=parse type=model
//ff:what unit — one stretch of a sentence that is read on its own: its letters, how many of them at its head are a sign of a pair or a span of code (not read; a particle may be written onto it), what that head is called, the candidates of a sign of a pair at its head (one for each depth it may open or close at) and whether that sign is also read as its letter alone, whether the unit begins an input line, whether a space stands right after it, whether its head is a sign of the unit table right after a digit (3" or 5': it may be read as a unit of measure), how many Han characters a round bracket right after it holds when it holds nothing else (gloss, glossAt; 0 when none), or, for letters alone in a bracket, how many stand right before that bracket (soundAt: 2 for 강산 of 江山[강산]), whether it stands alone in a round bracket written right onto a word (bracketedAt: III of 크로뮴(III)), the facts of its place that its letters do not show (Mark… flags: its input line holds no letter or digit, a space or the sentence's edge stands on both sides of it, it stands where a sum is written), the trace lines of the graphs that judged its head, and, for a span of code, the units the same letters make when its two backticks are read as a pair that opens and closes and what stands between them as words (others: `[:열기:1] … `[:닫기:1]), or, for two runs of Latin letters and digits joined by one slash, the units they make when the slash is read as the sign between two words (VR, /, AR; nil for any other unit)
package parse

// head is 0 and name "" for a plain unit, which is the text between
// two spaces or signs of a pair.
type unit struct {
	text       string
	head       int
	name       string
	candidates []pairing
	bare       bool
	first      bool
	spaced     bool
	notes      []string
	measure    bool
	gloss      int
	bracketed  bool
	facts      int
	others     []unit
}
