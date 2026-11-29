//ff:func feature=parse type=helper control=iteration dimension=1
//ff:what mateAt — the place, among the signs that stand open (outermost first), of the nearest quotation mark of another shape of the given sign's own mark (a double mark for a double one, a single mark for a single one: “ for ", ' for ’); -1 when the sign is no quotation mark or none stands open
package parse

func mateAt(stack []rune, row pairRow) int {
	for j := len(stack) - 1; j >= 0 && row.quote != 0; j-- {
		if stack[j] != row.kind && pairRows[stack[j]].quote == row.quote {
			return j
		}
	}
	return -1
}
