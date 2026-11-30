//ff:func feature=parse type=rule control=sequence
//ff:what newIndex — build the token index (an error for a spacing rule no name of SpacingArticles gives, and for a misses table that cannot be read: loadMisses): the stems and the closings the misses table gives as written wrong and the forms the stem of 것 or 거 may be written in (boundForms), the closed-set words, then a graph for every candidate of every particle, closing and slot of the tables, the graphs of the signs, the graph of a family name, the graphs of a new word and of a stem's restored syllable, and with a word table the particles read against the final consonant of the word before them (addMisfit) and the suffixes read so (addMisfitSuffixes), the suffix 째 read after a nominal (addOrderSuffix), the particles 는 and 를 put under a nominal's last syllable as a final consonant (addUnder), the markers and the closed-set words written as they are spoken (addSpoken, addSpokenWords), its keys, the stems the misses table gives as written wrong, the closings written with the ㅎ of a stem's last 하 fused into them (addHa), and a graph for each kind of stem, and the keys longer than a new word's stem may be (addFarKeys); with a word table the rules of a sentence, and a graph the case exception table names that is neither a marker graph nor a rule of a sentence of the index is an error (checkCases)
package parse

// The graphs of a new word and of a stem's restored syllable are
// addStems'.
func newIndex(o Options) (*index, error) {
	spacing, err := spacingSet(o.Spacing)
	if err != nil {
		return nil, err
	}
	misses, err := loadMisses(o.Misses)
	if err != nil {
		return nil, err
	}
	stems := stemMissesOf(misses)
	ix := &index{byKey: map[rune][]*entry{}, words: map[string]*entry{}, closed: map[string]int{}, lexed: o.Words != "", spacing: spacing}
	ix.stemMisses, ix.typoClosings, ix.boundForms = stems, closingMisses(misses), writtenForms(adnOnto, stems)
	ix.addWords()
	ix.addParticles()
	ix.addClosings()
	ix.addPicked()
	ix.addChains()
	ix.addNamed()
	ix.addSlots()
	if o.Words != "" {
		ix.addWide()
		ix.addMisfit()
		ix.addUnder()
		ix.addMisfitSuffixes()
		ix.addOrderSuffix()
		ix.addSpoken()
		ix.addSpokenWords()
	}
	ix.addCopula()
	ix.addFused()
	ix.addNouns()
	ix.addDots()
	ix.addPaths()
	ix.addPairs()
	ix.addSigns()
	ix.addForms()
	ix.addNumbers()
	ix.addSurname()
	ix.addStems()
	ix.addOpen()
	if o.Words == "" {
		ix.addFarKeys()
		ix.addEnds()
		return ix, nil
	}
	lex, total, err := loadWords(o.Words)
	if err != nil {
		return nil, err
	}
	ix.lex, ix.typos, ix.lexTotal, ix.layers = lex, map[string][]typo{}, total, layerCost
	ix.addMisses()
	ix.addAlts()
	ix.addHa()
	if o.Layers >= layerKnown && o.Layers <= layerCost {
		ix.layers = o.Layers
	}
	ix.addKinds()
	ix.addFarKeys()
	ix.addEnds()
	ix.addSentence()
	if err := ix.checkCases(); err != nil {
		return nil, err
	}
	return ix, nil
}
