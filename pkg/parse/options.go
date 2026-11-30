//ff:type feature=parse type=model
//ff:what Options — how a reader is set up: the path of a word table (none when empty), the path of a misses table (none when empty), how many layers of the word table are used (0 means all), and the spacing rules that are on (names of SpacingArticles; none when empty)
package parse

type Options struct {
	Words string
	// Misses is the path of the misses table (loadMisses). With none no
	// form is read as written wrong: no stem and no closing.
	Misses string
	Layers int
	// Spacing are the spacing rules that are on, by the number of their
	// article of the spelling rules. A reader with none on reads as it
	// did before the rules.
	Spacing []string
}
