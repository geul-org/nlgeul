package parse

import "github.com/geul-org/nlgeul/pkg/data"

// systems is the table of systems (systems.tsv): the system of the
// grammar each name is printed with in front of its kind and form
// (Name.String). One table holds them all, so that a name the code makes
// is given its system nowhere else; a name it does not hold is printed
// with no system, and a test of the names the tables make finds it.
var systems = data.Must(loadSystems(data.Must(data.Rows("systems", 3))))
