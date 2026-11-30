//ff:func feature=parse type=reader control=sequence
//ff:what stemCandidates — the candidates of the stem of a word as it is printed and looked up, each with its kind, name and verdict (one with no name and a verdict of 0 for a new word): the letters before the tail, with the last syllable as it was before a piece was fused into it, the word a fused form stands for, or known words bound by a slash or a hyphen (boundTypo: a word of them written wrong makes the right form of the whole); a stem no table lists may be two nominals of the word table bound by 사이시옷 (saisiotCandidates), and is a new word as well (before it, for one consonant letter with 씨 written onto it, a candidate read as a hidden name: guessHidden; and, with nothing after it and its letters a run of syllables written twice, a candidate guessed an adverb right after it: guessAdverbs) only up to newStemMax tokens (farNew; the stem alone, and not when it is the whole of its unit), a stem written wrong is the right form, judged as a misspelt form (misspeltCandidates) and by nothing else, with the letters it is written with; a stem of the tables is read once for each kind and each set that lets it stand (and behind them once more as the run of Latin letters and digits it is written with: knownRun, AI[:열:영숫자] behind AI[ko:열쇠:체언]; and a stem of letters that are a unit of the unit table, no Hangul syllables, once more for each line of it behind the words of the table: loneUnits, 700 m), an atom once for each name that joins it (and two runs joined by a slash alone once more as a new word: plainToo), a bound stem once for each candidate of its sign, a stem of 사이시옷 once before its new word (alone when the new word is too long), a stem of the tables, an atom and a stem no table lists once more after these as a number that is no run of digits with nothing in its word that tells it (loneNumbers: 사십, 十, II, two) and as the shape of its one letter that the tables of special letters name (loneForms: Ａ[:전각:로마자] behind Ａ[:열:영숫자]), and a stem of the tables as a unit with no number written onto it (loneUnits), and before these a stem that is a predicate's of the word table and ends its unit with nothing after it as that stem with no closing (bareStems: 주[ko:열쇠:동사]; after the new word of its letters when no kind of the table takes what follows); before these a greater number of Hangul right before the digits of its number (bigFront: 천 of 천500억), the prefix 제 and a run of digits inside a word (midOrder: 제1 of 요추제1) and a Roman numeral alone in a round bracket written onto a word (romanBracketed) and one Roman numeral letter of Unicode standing alone read by its shape (romanForms: Ⅲ[:로마 숫자:수] before Ⅲ[:수:로마십진]); and last of all a stem that is a name bound by hyphens once more as its pieces (piecesCandidates: h-Cat as h, - and Cat, *-LENGTH-*WORD with the asterisks of a glob) and a stem no table lists that is a run of Latin letters with Hangul after it once more whole as a new nominal (latinHeadCandidates: SK생명보험, which a new word's graph turns down for the change of script); and before all of these a stem that is a path by a reading the letters alone do not settle (namedTail: the Hangul after a path's last slash as its name, a path with no head and one slash) once as that path, and a stem that is initials written with full stops (initials: U.S., B.G.) once as a run of Latin letters no table lists; sole tells that the word is the whole of its unit, which the stem's graph is told, as it is told whether the stem is an auxiliary verb's written right after the 어/아 form of its main verb (auxAfterConn), whether it begins right after a number with the letters of a unit and a word written after a unit (unitWordAt), whether it is the dependent noun 것 or 거 written right after a modifying closing (boundAfterAdn), and, as main tells, whether it is a main verb's stem that begins its unit with an auxiliary verb written onto its 어/아 form (mainBeforeAux), and whether the tail reads it from a shortened form the standard does not take (clipped); the letters of a date written with full stops, its last full stop with them (dateStop: 2005.3.1.), are that date under the tail that names them (dateStopTails) and are read in no way under a tail of no piece that names no stem (no new word of those letters stands beside the date)
package parse

// A fused form's word is given by the closed set, so it is known under
// the form's name when no table has it. A reading of 사이시옷 is a guess
// made without the origin of the words (a loanword or a name may look the
// same), so the new word of the same letters stays beside it, unlike a
// word of the tables or a bound stem.
func (sc *scan) stemCandidates(b int, t tail, sole, main bool) []stemCandidate {
	stem := sc.letters(b, t.start)
	if t.base != 0 {
		stem = string(sc.s[b:t.start-1]) + string(t.base)
	}
	if t.shown != "" {
		stem = t.shown
	}
	if t.as != "" {
		return []stemCandidate{{kindCandidate{0, t.as, sc.ix.number}, stem, ""}}
	}
	if t.wrote != "" {
		if candidates := stemWith(stem, t.wrote, sc.ix.misspeltCandidates(stem, t.kinds, tailClass(t.pieces), sole)); len(candidates) > 0 {
			return candidates
		}
		if sc.farNew(b, t, sole) {
			return nil
		}
		return []stemCandidate{{kindCandidate{}, stem, t.wrote}}
	}
	front := stemWith(stem, "", append(append(append(sc.bigFront(b, stem, t), sc.midOrder(b, t)...), sc.romanBracketed(b, stem, t)...), sc.ix.romanForms(stem, t)...))
	if candidates := stemWith(stem, "", sc.ix.knownCandidates(stem, tailClass(t.pieces), sole, sc.auxAfterConn(b, stem, t), sc.unitWordAt(b, stem), sc.boundAfterAdn(b, stem), main, t.clipped)); len(candidates) > 0 {
		return append(append(append(front, candidates...), stemWith(stem, "", append(append(append(append(sc.bareStems(stem, t), sc.ix.loneUnits(stem, t)...), sc.ix.loneNumbers(stem, t)...), sc.ix.loneForms(stem, t)...), sc.knownRun(b, t.start, candidates)...))...), stemWith(stem, "", sc.ix.piecesCandidates(stem))...)
	}
	if candidates := stemWith(stem, "", kindCandidatesOf(sc.atomStem(b, t.start))); len(candidates) > 0 {
		return append(append(append(front, plainToo(stem, candidates)...), stemWith(stem, "", append(sc.ix.loneNumbers(stem, t), sc.ix.loneForms(stem, t)...))...), stemWith(stem, "", sc.ix.piecesCandidates(stem))...)
	}
	if t.label != "" {
		return []stemCandidate{{kindCandidate{0, t.label, 1}, stem, ""}}
	}
	if len(t.pieces) == 0 && len(sc.dateStop(b, t.start)) > 0 {
		return nil
	}
	named := stemWith(stem, "", kindCandidatesOf(append(sc.namedTail(b, t.start), sc.initials(b, t.start)...)))
	right, marks := sc.boundOf(stem, tailClass(t.pieces), t.boundTypo)
	wrote := ""
	if right != stem {
		wrote = stem
	}
	if candidates := stemWith(right, wrote, kindCandidatesOf(marks)); len(candidates) > 0 {
		return append(named, candidates...)
	}
	saisiot := append(append(front, named...), stemWith(stem, "", sc.ix.saisiotCandidates(stem, tailClass(t.pieces)))...)
	saisiot = append(saisiot, stemWith(stem, "", append(sc.ix.loneNumbers(stem, t), sc.ix.loneForms(stem, t)...))...)
	bare := append(append(stemWith(stem, "", sc.bareStems(stem, t)), stemWith(stem, "", sc.ix.piecesCandidates(stem))...), stemWith(stem, "", sc.ix.latinHeadCandidates(stem, tailClass(t.pieces)))...)
	if sc.farNew(b, t, sole) {
		return append(saisiot, bare...)
	}
	return append(append(append(append(saisiot, guessHidden(stem, tailClass(t.pieces))...), stemCandidate{kindCandidate{}, stem, ""}), guessAdverbs(stem, t)...), bare...)
}
