package parse

import (
	"github.com/geul-org/nlgeul/pkg/data"
)

// misses is the misses table (misses.tsv in the data package): the
// written forms this layer reads as written wrong, each with the reading
// it stands for, the right form marked with the form written
// (헤모글로빈[ko:열쇠:체언,오타정정:해모글로빈]). A written form may have
// more than one line, one for each reading. The table is kept apart from
// the word table and made outside this repository; it is not a rule:
// a form written wrong in a way the table does not hold is not read so.
// The lines of one piece that is a stem (of the word table's kinds or
// of a closed set) or a closing of the tables are put in as candidates
// (stemMisses, typoClosings); the others are held and not put in
// (missLine.why). A line this layer cannot read stops the program as it
// starts.
var misses = data.Must(data.Each("misses", 2, missRowOf))
