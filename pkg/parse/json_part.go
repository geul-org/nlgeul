//ff:type feature=parse type=model
//ff:what JSONPart — one part of a candidate as nlgeul parse --format json writes it: its letters, its name (Kind:Form, with the form it is written in when that is wrong; null for signs sent up as their letters; a stem no table lists has a guessed name, 추정:체언, 추정:용언 or 추정:부사), whether a table knows it (false for a stem no table knows, a new word), whether it leaves no trace in the letters (restored), what the letters do not show (hidden), and whether it is the stem
package parse

type JSONPart struct {
	Text     string  `json:"text"`
	Name     *string `json:"name"`
	Known    bool    `json:"known"`
	Restored bool    `json:"restored"`
	Hidden   string  `json:"hidden"`
	Stem     bool    `json:"stem"`
}
