//ff:func feature=parse type=helper control=sequence
//ff:what typoScan — a unit under reading with the small word table of testdata that has the right forms of misspelt forms of the misses table (words-typo.tsv), used up to the given layer, and the misses table of this repository (missesFile), its atoms found
package parse

func typoScan(text string, layers int) *scan {
	ix, err := newIndex(Options{Words: "testdata/words-typo.tsv", Misses: missesFile, Layers: layers})
	if err != nil {
		panic(err)
	}
	sc := &scan{ix: ix, s: []rune(text)}
	sc.prepare()
	return sc
}
