package parse

import (
	"github.com/geul-org/nlgeul/pkg/data"
)

// spokenWords are the closed-set words written as they are spoken or as
// an older way of speaking has them, each with the standard word it
// stands for: 그리구 for the conjunction 그리고 (as 구 is written for the
// closing 고, spokenMarkers). The word is printed with the letters as
// they stand and the name of the standard word (그리구[ko:접속 부사:그리고]).
// The rows are written down from the closed sets, not copied from a list
// or a dictionary, and the lines of spoken-words.tsv in the data package
// are the whole table. A row is read only with a word table
// (addSpokenWords), as the markers written as they are spoken are.
var spokenWords = data.Must(data.Map("spoken-words"))
