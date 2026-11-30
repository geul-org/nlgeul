package parse

// boundPiecesKind names, while a unit is read, a stem that is a name of
// pieces bound by hyphens (boundPieces: h-Cat, *-LENGTH-*WORD) read as
// those pieces; the name is never printed: the stem is sent up as its
// pieces (piecesWord). globName is what the asterisk of a glob pattern
// is called where it stands at a piece's head (any letters there:
// *[glob:기호:모두]), and bindName the hyphen that binds the pieces
// (-[:기호:붙임]).
const (
	boundPiecesKind = "붙임 조각"
	globName        = "기호:모두"
	bindName        = "기호:붙임"
)
