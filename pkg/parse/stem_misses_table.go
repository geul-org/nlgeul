package parse

// stemMisses are the stems written wrong that this layer reads: the
// lines of the misses table whose reading is one stem (stemMissesOf),
// each with the right form and the kind the reading names, in the
// order of the table (꺼 for the dependent noun 거, 해모글로빈 for the
// noun 헤모글로빈). They are read when there is a word table (addMisses).
var stemMisses = stemMissesOf(misses)
