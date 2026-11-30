//ff:func feature=parse type=reader control=iteration dimension=1
//ff:what prepare — find the atoms of a unit before it is read (and the letters of the tables of special letters that are read as a letter of their own, each one atom: formAtoms; and then the signs between letters that are also read as a word of their own, findMid, and the slash at the unit's head before Hangul, headSlash): an address, a mail address, a path or an option that the unit begins with (one atom, not read inside); then every run of Latin letters and digits (a run of digits and a unit of the table cut in two, splitUnits, and a run of digits and letters guessed to be a unit, guessedRuns; the first with the sign at the unit's head, when one was kept), and the names whose dots, slashes and hyphens a joining candidate stands for, a court case number the unit begins with (caseNumber: one atom, not read inside), a motor vehicle's registration number the unit begins with (plateNumber: one atom, not read inside), and then the cues of the spacing rules that are on (findCues), and last what the places of the unit are to a stem (how many tokens lie up to each, the letters as one string, the words of a bound stem) and from where a word that has its stem end at a place may begin (beginnings), and whether the Hangul after a path's last slash reads as markers on the path (cutMarked)
package parse

func (sc *scan) prepare() {
	sc.inside, sc.atoms, sc.numEnds, sc.adnEnds, sc.detEnds, sc.connEnds = make([]bool, len(sc.s)+1), map[int]atom{}, map[int]bool{}, map[int]bool{}, map[int]bool{}, map[int]bool{}
	sc.nounEnds = map[int]bool{}
	sc.ordEnds = map[int]bool{}
	sc.marks = make([]map[int]bool, len(sc.s)+1)
	whole := runsOf(sc.s)
	sc.wide = wideRuns(sc.s, whole)
	runs := sc.headRun(sc.after(sc.guessedRuns(splitUnits(sc.s, whole)), sc.wholeAtom()))
	for k := 0; k < len(runs); {
		chain := chainAt(sc.s, runs, k)
		sc.joinChain(chain)
		k += len(chain)
	}
	sc.formAtoms()
	sc.caseNumber()
	sc.plateNumber()
	sc.kept = map[int][]*path{}
	sc.registry()
	sc.findMid()
	sc.headSlash()
	sc.findCues()
	sc.countTokens()
	sc.placeLetters()
	sc.partStarts()
	sc.beginnings()
	sc.onSlash = sc.cutMarked()
}
