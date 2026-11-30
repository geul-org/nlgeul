package parse

// typoClosings are the closings written wrong that this layer reads:
// the lines of the misses table whose reading is one closing (closingMisses),
// each with the right closing it stands for, in the order of the table.
// A row whose Form has a Lead is the written form under the final
// consonant ㄹ (할께 for 할게: 하 + ㄹ께); a row of whole syllables is
// read after the stems the right closing is read after (먹을께 for
// 먹을게, 했읍니다 for 했습니다). The right closing is found by its name
// among the closings of the tables; every row has one (missLineOf
// stops at a line whose closing the tables do not have).
var typoClosings = closingMisses(misses)
