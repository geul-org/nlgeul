//ff:func feature=parse type=reader control=iteration dimension=1
//ff:what guessedRuns — the runs with each run of digits and letters guessed to be a unit (guessCut: 1688BU) split in two, the number and the letters: where the letters end is kept with where they begin (guess), and the run as a whole stays a stem too (wide)
package parse

func (sc *scan) guessedRuns(runs [][2]int) [][2]int {
	sc.guess = map[int]int{}
	var out [][2]int
	for k, r := range runs {
		cut, ok := sc.guessCut(runs, k)
		if !ok {
			out = append(out, r)
			continue
		}
		out = append(out, [2]int{r[0], cut}, [2]int{cut, r[1]})
		sc.guess[r[1]], sc.wide[r[0]] = cut, r[1]
	}
	return out
}
