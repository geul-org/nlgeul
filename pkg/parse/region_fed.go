//ff:func feature=parse type=helper control=iteration dimension=1
//ff:what fed — is a walk left in the frontier to take further, after the walks kept back (late: the reading a region of two readings does not lean to) are put in when they are due: once the region's first way is made, or when the frontier runs empty before that (the reading it leans to has no way); they are put in before every other walk (f is plus infinity), in the order of the nodes, and only once
package parse

import "math"

func (rg *region) fed() bool {
	if len(rg.late) > 0 && !rg.freed && (len(rg.out) > 0 || len(rg.front.items) == 0) {
		rg.freed = true
		for _, i := range rg.late {
			rg.front.push(&walk{node: i, f: math.Inf(1)})
		}
	}
	return len(rg.front.items) > 0
}
