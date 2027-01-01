// Package tree says what a file looks like once it is read.
package tree

import "fmt"

// Place is where something stands in a file. Both count from 1.
type Place struct{ Line, Column int }

// Before tells which of two places comes first.
func (p Place) Before(other Place) bool {
	return p.Line < other.Line || p.Line == other.Line && p.Column < other.Column
}

// Kind is one of the things a line is written with.
type Kind int

// The kinds of tokens.
const (
	End    Kind = iota // behind the last token of a line
	Name               // a word or a name
	Number             // digits
	Text               // what stands between the quotes
	Sign               // such as : or (
)

// Token is one piece of a line.
type Token struct {
	Kind  Kind
	Text  string
	Place Place
}

// Is tells whether it is this sign or this word.
func (t Token) Is(text string) bool { return t.Text == text && (t.Kind == Sign || t.Kind == Name) }

// Line is a line with the lines two spaces further in.
type Line struct {
	Tokens []Token
	Block  []*Line
}

// Mistake is what is wrong in a file, and where. Without a place it says so itself.
type Mistake struct {
	File  string
	Place Place
	Says  string
}

func (m Mistake) String() string {
	if m.Place.Line == 0 {
		return m.Says
	}
	return fmt.Sprintf("%s:%d:%d: %s", m.File, m.Place.Line, m.Place.Column, m.Says)
}
