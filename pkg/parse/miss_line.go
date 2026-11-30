//ff:type feature=parse type=model
//ff:what missLine — one line of the misses table as this layer reads it: the written form, how many pieces the reading has, and what the reading stands for when it is put in as a candidate (a stem: the right form and its kind; a closing: the written form's lead and syllables and the right closing's name), or why it is not put in
package parse

// A reading is put in when it is one piece that is a stem (stem) or a
// closing of the tables (closing); why is "" then. right is the right
// form of a stem; kind its kind (a kind of kindOrder). form and lead are
// the written form of a closing as an entry has them, name the index
// name of the right closing (맺음:ㄹ게).
type missLine struct {
	wrong   string
	pieces  int
	stem    bool
	right   string
	kind    int
	closing bool
	form    string
	lead    int
	name    string
	why     string
}
