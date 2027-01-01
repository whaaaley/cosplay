package program

import (
	"fmt"
	"slices"

	"github.com/whaaaley/cosplay/src/tree"
	"github.com/whaaaley/cosplay/src/words"
)

// begins holds the words that can begin a line, by what they stand in. Top is the file itself.
var begins = map[string][]string{
	"top":     {"from", "use", "app", "theme", "ready", "screen", "form", "confirm", "part"},
	"app":     {"layout", "menu"},
	"ready":   {"at", "heading", "then"},
	"screen":  {"at", "heading", "who", "layout", "const", "on", "main", "aside"},
	"main":    {"button", "items", "section", "card", "paragraph", "picture", "article", "if"},
	"section": {"button", "items", "card", "paragraph", "picture", "article", "if"},
	"card":    {"button", "paragraph", "picture"},
	"items":   {"empty", "search", "sort", "press", "switch", "column", "field", "button"},
	"form":    {"heading", "const", "paragraph", "field", "button"},
	"confirm": {"heading", "const", "paragraph", "button"},
}

// Read turns the lines of a file into what they describe. The names in it aren't looked up yet.
func Read(name string, lines []*tree.Line) *File {
	r := &reading{file: &File{Name: name, Place: tree.Place{Line: 1, Column: 1}}}
	for _, line := range lines {
		if c, ok := r.begin(line, "top"); ok {
			r.top(c, line)
		}
	}
	return r.file
}

type reading struct{ file *File }

func (r *reading) wrong(place tree.Place, says string, parts ...any) {
	r.file.Mistakes = append(r.file.Mistakes, tree.Mistake{Place: place, Says: fmt.Sprintf(says, parts...)})
}

// begin reads the word a line begins with and its colon. It gives false when the line can't be read.
func (r *reading) begin(line *tree.Line, block string) (*cursor, bool) {
	c := &cursor{reading: r, line: line}
	word := c.next()
	isWord := slices.Contains(words.All(), word.Text) || slices.Contains(words.Shared(), word.Text)
	switch {
	case word.Kind != tree.Name:
		r.wrong(word.Place, "a line begins with a word")
		return c, false
	case !isWord:
		r.wrong(word.Place, "%s is no word of the language", word.Text)
		return c, false
	case !slices.Contains(begins[block], word.Text):
		where := block
		if block == "top" {
			where = "the file itself"
		}
		r.wrong(word.Place, "%s can't stand in %s", word.Text, where)
		return c, false
	}
	r.says(word)
	c.word = word
	hasColon := c.take(":")
	if words.Describes(word.Text) && !hasColon {
		r.wrong(word.Place, "%s describes, so it needs a colon", word.Text)
	}
	if !words.Describes(word.Text) && hasColon {
		r.wrong(word.Place, "%s takes no colon", word.Text)
	}
	return c, true
}

// leaf ends a line that has no block.
func (c *cursor) leaf() bool {
	isRead := c.end()
	if len(c.line.Block) > 0 {
		c.wrong(c.line.Block[0].Tokens[0].Place, "nothing above this takes a block here")
		return false
	}
	return isRead
}

func (r *reading) top(c *cursor, line *tree.Line) {
	switch c.word.Text {
	case "from":
		from := From{Domain: c.name("a domain")}
		if c.need("take") && c.need("{") {
			from.Takes = c.names("}")
			c.leaf()
		}
		r.file.From = append(r.file.From, from)
	case "use":
		use := Use{Tool: c.name("a tool"), Place: c.word.Place}
		if c.need("for") {
			use.Jobs = append(use.Jobs, c.name("a job"))
			for c.take(",") {
				use.Jobs = append(use.Jobs, c.name("a job"))
			}
			c.leaf()
		}
		r.file.Uses = append(r.file.Uses, use)
	case "app":
		r.app(c, line)
	case "theme":
		r.theme(c, line)
	case "ready":
		r.ready(c, line)
	case "part":
		r.file.Parts = append(r.file.Parts, &Part{Place: c.word.Place, Name: c.name("a name"), Params: c.params()})
		c.leaf()
	case "screen":
		r.screen(c, line)
	case "form", "confirm":
		r.form(c, line)
	}
}

func (r *reading) app(c *cursor, line *tree.Line) {
	if r.file.App != nil {
		r.wrong(c.word.Place, "app stands there twice")
	}
	made := &App{Place: c.word.Place, Name: c.name("a name")}
	c.end()
	seen := seen{}
	for _, one := range line.Block {
		c, ok := r.begin(one, "app")
		if !ok {
			continue
		}
		if c.word.Text == "layout" {
			made.Layout = c.name("a frame")
		} else {
			made.MenuPlace = c.word.Place
			made.Menu = []Name{c.name("a screen")}
			for c.take(",") {
				made.Menu = append(made.Menu, c.name("a screen"))
			}
		}
		c.leaf()
		seen.once(c)
	}
	r.file.App = made
}

// theme reads the settings. Their names belong to the layer, so none is a word.
func (r *reading) theme(c *cursor, line *tree.Line) {
	if r.file.Theme != nil {
		r.wrong(c.word.Place, "theme stands there twice")
	}
	made := &Theme{Place: c.word.Place}
	c.end()
	for _, one := range line.Block {
		c := &cursor{reading: r, line: one}
		setting := Setting{Name: c.name("a setting")}
		if c.need(":") {
			setting.Value = c.name("its value")
		}
		c.leaf()
		made.Settings = append(made.Settings, setting)
	}
	r.file.Theme = made
}

func (r *reading) ready(c *cursor, line *tree.Line) {
	made := &Ready{Place: c.word.Place, Name: c.name("a ready screen")}
	made.Whole = c.end()
	seen := seen{}
	for _, one := range line.Block {
		c, ok := r.begin(one, "ready")
		if !ok {
			made.Whole = false
			continue
		}
		switch c.word.Text {
		case "at":
			made.At = c.text()
		case "heading":
			made.Heading = c.text()
		case "then":
			if c.need("go") {
				made.Then = c.open("a screen")
			}
		}
		made.Whole = c.leaf() && made.Whole
		seen.once(c)
	}
	r.file.Ready = append(r.file.Ready, made)
}

func (r *reading) screen(c *cursor, line *tree.Line) {
	made := &Screen{Place: c.word.Place, Name: c.name("a name"), Params: c.params()}
	made.Whole = c.end()
	seen := seen{}
	for _, one := range line.Block {
		c, ok := r.begin(one, "screen")
		if !ok {
			made.Whole = false
			continue
		}
		switch c.word.Text {
		case "const":
			made.Loads = append(made.Loads, c.load())
			continue
		case "on":
			made.On = append(made.On, c.on())
			continue
		case "main":
			made.Whole = c.end() && made.Whole
			made.Main = r.pieces(one, "main")
		case "aside":
			made.Whole = c.end() && made.Whole
			made.AsidePlace = c.word.Place
			made.Aside = r.pieces(one, "main")
		default:
			c.about(made)
			made.Whole = c.leaf() && made.Whole
		}
		seen.once(c)
	}
	r.file.Screens = append(r.file.Screens, made)
}

// about reads a line that describes a screen.
func (c *cursor) about(made *Screen) {
	switch c.word.Text {
	case "at":
		made.At = c.text()
	case "heading":
		made.Heading = c.text()
	case "who":
		place := c.peek().Place
		if c.take("anyone") {
			made.Who = Name{Text: "anyone", Place: place}
		} else {
			c.fail(place, "only anyone can stand here yet")
			c.at = len(c.line.Tokens)
		}
	case "layout":
		made.Layout = c.name("a frame")
	}
}

func (c *cursor) on() On {
	token := c.peek()
	made := On{Answer: c.name("an answer"), Says: c.text()}
	if slices.Contains(words.Shared(), token.Text) {
		c.says(token)
	}
	c.leaf()
	return made
}

// pieces reads what stands on a screen, in a section or in a card. An if takes what stands around it.
func (r *reading) pieces(line *tree.Line, block string) []Piece {
	var pieces []Piece
	for _, one := range line.Block {
		if len(one.Tokens) > 1 && one.Tokens[0].Kind == tree.Name && one.Tokens[1].Is("(") && one.Tokens[0].Text != "if" {
			c := &cursor{reading: r, line: one}
			pieces = append(pieces, Piece{Place: one.Tokens[0].Place, Use: c.open("a form or a part")})
			c.leaf()
			continue
		}
		if c, ok := r.begin(one, block); ok {
			piece := r.piece(c, one, block)
			piece.Place = one.Tokens[0].Place
			pieces = append(pieces, piece)
		}
	}
	return pieces
}

func (r *reading) piece(c *cursor, line *tree.Line, block string) Piece {
	switch c.word.Text {
	case "button":
		return Piece{Button: c.button()}
	case "items":
		return Piece{Items: r.items(c, line)}
	case "section", "card":
		made := &Section{Title: c.text(), IsCard: c.word.Text == "card"}
		c.end()
		made.Body = r.pieces(line, c.word.Text)
		return Piece{Section: made}
	case "paragraph":
		return Piece{Paragraph: c.paragraph()}
	case "picture":
		made := &Picture{File: c.text(), Says: c.text()}
		c.leaf()
		return Piece{Picture: made}
	case "article":
		made := c.text()
		c.leaf()
		return Piece{Article: &made}
	}
	made := &If{}
	c.need("(")
	made.Value = c.value()
	made.IsMissing = c.take("==")
	if !made.IsMissing {
		c.need("!=")
	}
	c.need("Nothing")
	c.need(")")
	c.end()
	made.Body = r.pieces(line, block)
	return Piece{If: made}
}

func (r *reading) items(c *cursor, line *tree.Line) *Items {
	made := &Items{Item: c.name("a name for each row")}
	if c.need("of") {
		made.Of = c.name("what was loaded")
	}
	place := c.peek().Place
	if c.take("newest") {
		made.Newest = Name{Text: "newest", Place: place}
	}
	made.As = c.as()
	c.end()
	seen := seen{}
	for _, one := range line.Block {
		c, ok := r.begin(one, "items")
		if !ok {
			continue
		}
		switch c.word.Text {
		case "switch", "column", "field", "button":
			made.Cells = append(made.Cells, c.cell())
			continue
		case "empty":
			made.Empty = c.text()
		case "search":
			made.Search = []Name{c.path("a field")}
			for c.take(",") {
				made.Search = append(made.Search, c.path("a field"))
			}
		case "sort":
			made.Sort = []Sort{c.sort()}
			for c.take(",") {
				made.Sort = append(made.Sort, c.sort())
			}
		case "press":
			made.Press = c.press()
		}
		c.leaf()
		seen.once(c)
	}
	return made
}

func (c *cursor) sort() Sort {
	return Sort{Field: c.path("a field"), IsNewest: c.take("newest")}
}

func (c *cursor) press() *Button {
	switch {
	case c.take("go"):
		return &Button{Go: c.open("a screen")}
	case c.take("open"):
		return &Button{Open: c.open("a form or a question")}
	}
	c.fail(c.peek().Place, "go or open is missing here")
	return nil
}

func (c *cursor) cell() Cell {
	switch c.word.Text {
	case "switch":
		made := &Switch{Field: c.name("a field"), Label: c.text()}
		if c.need("act") {
			made.Act = c.ask("act")
			c.leaf()
		}
		return Cell{Switch: made}
	case "column":
		made := &Column{Place: c.word.Place, Field: c.path("a field"), Label: c.text(), As: c.as()}
		c.leaf()
		return Cell{Column: made}
	case "field":
		return Cell{Field: c.field(true)}
	}
	return Cell{Button: c.button()}
}

func (r *reading) form(c *cursor, line *tree.Line) {
	block := c.word.Text
	made := &Form{IsQuestion: block == "confirm", Place: c.word.Place, Name: c.name("a name"), Params: c.params()}
	made.Whole = c.end()
	seen := seen{}
	for _, one := range line.Block {
		c, ok := r.begin(one, block)
		if !ok {
			made.Whole = false
			continue
		}
		switch c.word.Text {
		case "heading":
			made.Heading = c.text()
			made.Whole = c.leaf() && made.Whole
			seen.once(c)
		case "const":
			made.Loads = append(made.Loads, c.load())
		case "paragraph":
			made.Paragraphs = append(made.Paragraphs, c.paragraph())
		case "field":
			made.Fields = append(made.Fields, c.field(false))
		case "button":
			made.Button = c.button()
			seen.once(c)
		}
	}
	r.file.Forms = append(r.file.Forms, made)
}

// seen holds the words of a block that stand there at most once.
type seen map[string]bool

func (s seen) once(c *cursor) {
	if s[c.word.Text] {
		c.wrong(c.word.Place, "%s stands there twice", c.word.Text)
	}
	s[c.word.Text] = true
}
