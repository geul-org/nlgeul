//ff:func feature=parse type=reader control=iteration dimension=1
//ff:what piecesWord — a word whose stem is a name bound by hyphens read as its pieces (its first part, a stem named boundPiecesKind) with that part as the pieces: each asterisk of a glob at a piece's head as *[glob:기호:모두] (globName), each run as it is read alone (aloneName), each hyphen as -[:기호:붙임] (bindName), the first piece the word's stem (*[glob:기호:모두]+-[:기호:붙임]+LENGTH[ko:열쇠:체언]+-[:기호:붙임]+*[glob:기호:모두]+WORD[ko:열쇠:체언]); the parts after the stem follow as they are; any other word is given back as it is
package parse

import "strings"

func (ix *index) piecesWord(w Eojeol) Eojeol {
	if len(w.Parts) == 0 || !w.Parts[0].Stem || w.Parts[0].Name != (Name{Kind: boundPiecesKind}) {
		return w
	}
	var parts []Part
	for k, p := range boundPieces(w.Parts[0].Text) {
		if k > 0 {
			parts = append(parts, Part{Text: "-", Name: nameOf(bindName)})
		}
		run := strings.TrimPrefix(p, "*")
		if run != p {
			parts = append(parts, Part{Text: "*", Name: nameOf(globName)})
		}
		if run != "" {
			parts = append(parts, Part{Text: run, Name: ix.aloneName(run)})
		}
	}
	parts[0].Stem = true
	w.Parts = append(parts, w.Parts[1:]...)
	return w
}
