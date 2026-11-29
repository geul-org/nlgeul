package parse

import "slices"

// apartEnds are the kinds of the last piece of a word that a particle
// written apart after it cannot belong to (apartParticleRule): a
// particle, the copula, and a closing. apartBefore are the kinds or the
// whole names of the stem of a word right before such a particle that
// it may belong to although they are no nominal: a closing sign of a
// pair (its kind), a run of Latin letters and digits, words or runs
// joined with a hyphen (the kind 붙임 of 붙임:-, and hyphenName) and a
// code (a dash is told by its last piece: apartDash).
var (
	apartEnds   = slices.Concat(particleKinds, []string{"서술격"}, predKinds)
	apartBefore = []string{shutName, runName, "붙임", hyphenName, codeName}
)
