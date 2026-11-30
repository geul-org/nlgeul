//ff:func feature=rule type=helper control=sequence
//ff:what TestPieceFactsQuoteShut — the field QuoteShut sets the flag PieceQuoteShut alone, adds up with the other flags (Quoted), and Quoted alone does not set it
package rule

import "testing"

func TestPieceFactsQuoteShut(t *testing.T) {
	if got := pieceFacts(Piece{Next: 1, QuoteShut: true}); got != PieceQuoteShut {
		t.Fatalf("%b, want %b", got, PieceQuoteShut)
	}
	if got := pieceFacts(Piece{Next: 1, Quoted: true, QuoteShut: true}); got != PieceQuoted|PieceQuoteShut {
		t.Fatalf("%b", got)
	}
	if pieceFacts(Piece{Next: 1, Quoted: true})&PieceQuoteShut != 0 {
		t.Fatal("Quoted alone does not set it")
	}
}
