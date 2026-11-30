//ff:type feature=parse type=model
//ff:what suffixRow — one line of the table of suffixes: the suffix as a particle named 접미:<form> (for one read after a nominal, with what must stand before it and its place in chains) and what the line tells of it as bits (its place; suffixLong, suffixNumber)
package parse

type suffixRow struct {
	entry entry
	marks int
}
