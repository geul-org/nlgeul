//ff:func feature=parse type=helper control=sequence
//ff:what withStemMisses — for the test given, the stems written wrong are the ones given in place of the misses table's (an index built in the test reads them: addMisses), the table's own again when the test ends
package parse

import "testing"

func withStemMisses(t *testing.T, ms ...stemMiss) {
	old := stemMisses
	stemMisses = ms
	t.Cleanup(func() { stemMisses = old })
}
