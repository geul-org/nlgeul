package parse

// emphObjName is 를 of emphasis right after an adverbial particle
// (집에를 가다, 어디로를 가니): the auxiliary particle 를 Urimalsaem gives
// after the particles 에 and 으로. It stands where the emphatic 가
// stands (rule.LinkEmph: after an adverbial or a directional particle,
// with nothing after it), and only after the particles of emphObjAfter
// (emphKept): not after 서 or 에서 (지정서를 is a noun with 를). The
// tables give it no count.
const emphObjName = "보조사:를"

var emphObjAfter = []string{"부사격:에", "부사격:으로", "부사격:로"}

// anyName is the auxiliary particle 고 written right after an adverbial
// particle (무엇에고, 어디에서고, 누구에게고: whichever it may be; the 고
// that stands for 이고 after a vowel). On a stem its letters are those
// of the copula's dropped stem and the closing 고 (학교고), which is how
// they are read there, so it is read only after a particle: where the
// emphatic 가 stands (rule.LinkEmph), and only after the particles of
// anyAfter (emphKept), which tell where, from where and to whom. The
// tables give it no count.
const anyName = "보조사:고"

var anyAfter = []string{"부사격:에", "부사격:에서", "부사격:에게", "부사격:한테"}

// emphAfter gives, for each particle read only after some particles
// (emphKept), the names of those particles.
var emphAfter = map[string][]string{emphObjName: emphObjAfter, anyName: anyAfter}
