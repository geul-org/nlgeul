//ff:type feature=parse type=model
//ff:what entry — one candidate of one marker in the token index: its graph's name, its surface form and how it attaches, its class and place, whether it is read only with a piece after it, whether it is read only where one is called (at the end of its unit's letters before a comma or an exclamation mark), whether it is read only right after a quotation mark that may close (quoted: the 고 of quotation), whether it is read against the tables' attachment rule, whether it is a particle read against the final consonant of the word before it, its observed count, its judgment graph, and for an entry that reads a closing written wrong the letters it is written with and the right closing it stands for
package parse

import "github.com/park-jun-woo/toulmin/go/pkg/toulmin"

// wide marks what is read only with a word table; gate is then the
// graph the word before must pass, and tail the kind of tail the piece
// makes when it is not the usual one. slot is, for a particle, its kind in chains (rule.Link…); for a slot
// before a closing, its order. bars, needs and holds are a closing's
// ways with the copula stem 이: it does not attach to it, attaches only
// to it (or to 아니), or holds it. lead is 0 for a form of whole syllables, rule.LeadVowel, or the final
// consonant the piece puts under the syllable before form. eu tells
// that a closing takes the link vowel 으 after a consonant, and head
// what a slot or closing begins with (head…). loose marks a form read
// where the tables do not let it attach (은 after a stem's ㄹ): its
// graph rebuts it. misfit marks a particle read against the final
// consonant of the word before it (addMisfit: 는 after a consonant, 은
// after a vowel): after is then where the other form of its pair is
// right, and its graph rebuts it. wrote is, for an entry that reads a closing written
// wrong (typoClosings), its written form with its lead (ㄹ께, 을께, 읍니다),
// and right the right closing as it is printed ((ㄹ)게, 습니다); both
// are "" for any other entry. ended marks a particle read only right
// after a closing (그려, the 야 after a closing that ends in a consonant). Such an entry has the name, the class and
// every way of attaching of the right closing, so that each list and
// exception that asks for the name holds for it as it does for the right one.
// split marks a closing whose graph lifts the exception of a closed-set
// word written with the same letters when a predicate's stem of the word
// table stands before the closing (markerGraph): judge then hands the
// graph the kinds of the letters before it. mate marks the candidate of
// a quotation mark that closes a mark of another shape (addMateShut).
type entry struct {
	name   string
	form   string
	class  int
	lead   int
	after  int
	slot   int
	kase   int
	noYo   bool
	inner  bool
	called bool
	quoted bool
	ended  bool
	bars   bool
	needs  bool
	holds  bool
	wide   bool
	loose  bool
	misfit bool
	eu     bool
	head   int
	tail   int
	gate   *entry
	count  int
	wrote  string
	right  string
	split  bool
	mate   bool
	g      *toulmin.Graph
}
