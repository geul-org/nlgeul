package parse

// plainDeterminers are the determiners of the closed set that are sent
// up under the word table's name (한[ko:열쇠:관형사]) and not under the set's
// (관형사:한). In the search and in the rules of a sentence such a word
// keeps the set's name, so that everything that reads it as a determiner
// of the closed set reads it as before; the name is changed where a
// segment is sent up (plainSegment), and the candidate the word table
// names the same way, which then prints the same, is left out behind it.
var plainDeterminers = []string{"한"}
