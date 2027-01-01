// Package program says what a file describes, and reads it from the lines of that file.
package program

import (
	"github.com/whaaaley/cosplay/src/contract"
	"github.com/whaaaley/cosplay/src/tree"
)

// Name is a name or a text as it stands in a file. Names with dots between them are one, such as chat.name.
type Name struct {
	Text  string
	Place tree.Place
}

// Program is everything in one folder.
type Program struct {
	// Tools holds the tool for each job.
	Tools map[string]string
	// App is the file about the whole app. Files are the others, by the alphabet.
	App   *File
	Files []*File
}

// File is one domain, or the file about the whole app.
type File struct {
	Name     string
	Place    tree.Place
	From     []From
	Uses     []Use
	App      *App
	Theme    *Theme
	Ready    []*Ready
	Screens  []*Screen
	Forms    []*Form
	Parts    []*Part
	Mistakes []tree.Mistake
	// Words holds each word of the language that stands in the file as one.
	Words []Name
	// CanMiss holds each value that something in a row needs and that can be missing there.
	CanMiss []Name
}

// From is a line that takes procedures and screens from a domain.
type From struct {
	Domain Name
	Takes  []Name
}

// Use is a line that names the tool for some jobs.
type Use struct {
	Tool  Name
	Jobs  []Name
	Place tree.Place
}

// App is what belongs to the whole app.
type App struct {
	Name, Layout Name
	Menu         []Name
	Place        tree.Place
	MenuPlace    tree.Place
}

// Theme holds the settings of the look.
type Theme struct {
	Settings []Setting
	Place    tree.Place
}

// Setting is one of them.
type Setting struct{ Name, Value Name }

// Ready is a screen that comes finished from a library.
type Ready struct {
	Name, At, Heading Name
	Then              *Open
	Place             tree.Place
	Whole             bool
}

// Part is a piece written by hand in the framework.
type Part struct {
	Name   Name
	Params []*Param
	Place  tree.Place
}

// Param is a parameter. Its type is an id or a secret of a table, the name of an article, or what a procedure gives.
type Param struct {
	Name Name
	// Of and Kind are written with a dot between them: TodoList.id, listTodos.row.
	Of, Kind Name
	Type     contract.Type
	// Row is the procedure whose row it is, and Answer the one whose whole answer it is.
	Row, Answer *Procedure
}

// Procedure is one of a contract, with the domain it belongs to. The articles of a folder are one too, without a domain.
type Procedure struct {
	*contract.Procedure
	Domain string
	// Binding is what the written code calls it. Two domains can each have a procedure of the same name.
	Binding string
	// Lacks names the first article of the folder without a field. It is nil for what a back end offers.
	Lacks func(field string) string
}

// Screen is one page.
type Screen struct {
	Name, At, Heading, Who, Layout Name
	Place, AsidePlace              tree.Place
	Params                         []*Param
	Loads                          []*Load
	On                             []On
	Main, Aside                    []Piece
	// Whole is false when a line in it couldn't be read, so nothing is called missing.
	Whole bool
}

// On is what stands there instead when the answer is another one.
type On struct{ Answer, Says Name }

// Load is a const with what was asked for, or with the articles of a folder.
type Load struct {
	Name     Name
	Ask      *Ask
	Articles Name
	// Rows is what gives the rows, once it is known.
	Rows *Procedure
	// Place is where load, follow or articles stands.
	Place tree.Place
}

// Ask asks a procedure.
type Ask struct {
	// Way is load, follow or act.
	Way       string
	Name      Name
	Args      []*Value
	Procedure *Procedure
}

// Open hands values to a form, a question, a part or a screen.
type Open struct {
	Name   Name
	Args   []*Value
	Form   *Form
	Part   *Part
	Screen *Screen
}

// Value is a name, or a field of it.
type Value struct {
	Name, Field Name
	Type        contract.Type
	Row, Answer *Procedure
	// From says what the name stands for.
	From Origin
}

// String gives it as it stands in the file.
func (v *Value) String() string {
	if v.Field.Text == "" {
		return v.Name.Text
	}
	return v.Name.Text + "." + v.Field.Text
}

// Origin is where a value comes from.
type Origin int

// The origins of a value.
const (
	FromParam  Origin = iota // a parameter
	FromItem                 // the row the block is about
	FromField                // what was typed
	FromNew                  // what a switch or a field of a row was turned to
	FromAnswer               // what was loaded
	FromList                 // rows that were loaded
)

// Piece is something on a screen. One of its fields is set, besides its place.
type Piece struct {
	Place     tree.Place
	Button    *Button
	Items     *Items
	Section   *Section
	Paragraph *Paragraph
	Picture   *Picture
	Article   *Name
	If        *If
	// Use is a form or a part in its place.
	Use *Open
}

// Section is a part of a page with a title of its own. A card is a short one.
type Section struct {
	Title  Name
	IsCard bool
	Body   []Piece
}

// Paragraph is a text, or a value with the component that shows it.
type Paragraph struct {
	Text, As Name
	Value    *Value
}

// Picture is a file, and what it shows in words.
type Picture struct{ File, Says Name }

// If shows its block when a value is missing, or when it isn't.
type If struct {
	Value     *Value
	IsMissing bool
	Body      []Piece
}

// Button does one thing when it is pressed.
type Button struct {
	Label Name
	Act   *Ask
	Open  *Open
	Go    *Open
	// Then is the screen it goes to once what was asked has worked.
	Then *Open
}

// Items shows rows.
type Items struct {
	Item, Of  Name
	Empty, As Name
	// Newest is where the word stands, if it does.
	Newest Name
	Search []Name
	Sort   []Sort
	Press  *Button
	Load   *Load
	Cells  []Cell
}

// Sort is a field to sort by.
type Sort struct {
	Field    Name
	IsNewest bool
}

// Cell is something in each row: a button, a switch, a column or a field.
type Cell struct {
	Button *Button
	Switch *Switch
	Column *Column
	Field  *Field
}

// Switch turns a field on and off.
type Switch struct {
	Field, Label Name
	Act          *Ask
}

// Column shows a field.
type Column struct {
	Field, Label, As Name
	Type             contract.Type
	Place            tree.Place
}

// Field asks for a value. In a row it is saved as soon as it changes.
type Field struct {
	Field, Label, As Name
	Type             contract.Type
	// Start is what it begins with, and StartPlace where its = stands.
	Start      *Value
	StartPlace tree.Place
	Among      *Among
	Act        *Ask
	Place      tree.Place
}

// Among offers rows to choose from, or a row opened in each, and shows one field of them.
type Among struct {
	Of, Field, Show Name
	Load            *Load
}

// Form asks for the input of a procedure. A question is a form that is only confirmed.
type Form struct {
	IsQuestion    bool
	Name, Heading Name
	Place         tree.Place
	Params        []*Param
	Loads         []*Load
	Paragraphs    []*Paragraph
	Fields        []*Field
	Button        *Button
	Whole         bool
	// IsPlaced and IsOpened tell how it is used.
	IsPlaced, IsOpened bool
}

// Pieces gives each of these pieces with those inside of them.
func Pieces(pieces []Piece) []Piece {
	var all []Piece
	for _, one := range pieces {
		all = append(all, one)
		if one.Section != nil {
			all = append(all, Pieces(one.Section.Body)...)
		}
		if one.If != nil {
			all = append(all, Pieces(one.If.Body)...)
		}
	}
	return all
}
