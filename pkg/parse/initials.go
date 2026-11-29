//ff:func feature=parse type=reader control=sequence
//ff:what initials — the candidate of a stem from b to end that is initials written with full stops, the last full stop with them (initialsStart: U.S., B.G.): a run of Latin letters no table lists (runName), with that run's verdict; nothing when the stem is no such initials or a Latin letter, digit or underscore stands right after it
package parse

import "github.com/geul-org/nlgeul/pkg/rule"

func (sc *scan) initials(b, end int) []markCandidate {
	if end <= b || initialsStart(sc.s[:end], end) != b || rule.RunRune(sc.at(end)) {
		return nil
	}
	return []markCandidate{{runName, sc.ix.run}}
}
