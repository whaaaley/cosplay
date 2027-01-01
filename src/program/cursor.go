package program

import (
	"unicode/utf8"

	"github.com/whaaaley/cosplay/src/tree"
)

// cursor reads one line from left to right. After its first mistake it names no other in that line.
type cursor struct {
	*reading
	line   *tree.Line
	word   tree.Token
	at     int
	broken bool
}

func (c *cursor) peek() tree.Token {
	if c.at < len(c.line.Tokens) {
		return c.line.Tokens[c.at]
	}
	last := c.line.Tokens[len(c.line.Tokens)-1]
	behind := last.Place
	behind.Column += utf8.RuneCountInString(last.Text)
	if last.Kind == tree.Text {
		behind.Column += 2
	}
	return tree.Token{Kind: tree.End, Place: behind}
}

func (c *cursor) next() tree.Token {
	token := c.peek()
	c.at++
	return token
}

// take goes over a sign or a word of the language, if it stands here.
func (c *cursor) take(text string) bool {
	token := c.peek()
	if !token.Is(text) {
		return false
	}
	c.at++
	if token.Kind == tree.Name {
		c.says(token)
	}
	return true
}

func (r *reading) says(word tree.Token) {
	r.file.Words = append(r.file.Words, Name{Text: word.Text, Place: word.Place})
}

func (c *cursor) fail(place tree.Place, says string, parts ...any) {
	if !c.broken {
		c.wrong(place, says, parts...)
	}
	c.broken = true
}

func (c *cursor) need(text string) bool {
	if c.take(text) {
		return true
	}
	c.fail(c.peek().Place, "%s is missing here", text)
	return false
}

func (c *cursor) name(what string) Name {
	if c.peek().Kind != tree.Name {
		c.fail(c.peek().Place, "%s is missing here", what)
		return Name{Place: c.peek().Place}
	}
	token := c.next()
	return Name{Text: token.Text, Place: token.Place}
}

// path reads names with dots between them, such as chat.name, as one.
func (c *cursor) path(what string) Name {
	made := c.name(what)
	for c.take(".") {
		made.Text += "." + c.name("a field").Text
	}
	return made
}

func (c *cursor) text() Name {
	if c.peek().Kind != tree.Text {
		c.fail(c.peek().Place, "a text in quotes is missing here")
		return Name{Place: c.peek().Place}
	}
	token := c.next()
	if token.Text == "" {
		c.fail(token.Place, "this text is empty")
	}
	return Name{Text: token.Text, Place: token.Place}
}

// end tells whether the line was read to its end without a mistake.
func (c *cursor) end() bool {
	if c.at < len(c.line.Tokens) {
		c.fail(c.peek().Place, "nothing more can stand on this line")
	}
	return !c.broken
}

func (c *cursor) names(closing string) []Name {
	names := []Name{c.name("a name")}
	for c.take(",") {
		names = append(names, c.name("a name"))
	}
	c.need(closing)
	return names
}

func (c *cursor) params() []*Param {
	var params []*Param
	if !c.need("(") || c.take(")") {
		return nil
	}
	for !c.broken {
		made := &Param{Name: c.name("a parameter")}
		if c.need(":") {
			made.Of = c.name("a type")
			if c.take(".") {
				made.Kind = c.name("id or row")
			}
		}
		params = append(params, made)
		if !c.take(",") {
			c.need(")")
			break
		}
	}
	return params
}

func (c *cursor) args() []*Value {
	var args []*Value
	if !c.need("(") || c.take(")") {
		return nil
	}
	for !c.broken {
		args = append(args, c.value())
		if !c.take(",") {
			c.need(")")
			break
		}
	}
	return args
}

func (c *cursor) value() *Value {
	value := &Value{Name: c.name("a value")}
	if c.take(".") {
		value.Field = c.path("a field")
	}
	return value
}

func (c *cursor) ask(way string) *Ask {
	return &Ask{Way: way, Name: c.name("a procedure"), Args: c.args()}
}

func (c *cursor) open(what string) *Open {
	return &Open{Name: c.name(what), Args: c.args()}
}

func (c *cursor) button() *Button {
	made := &Button{Label: c.text()}
	switch {
	case c.take("act"):
		made.Act = c.ask("act")
		if c.take("then") && c.need("go") {
			made.Then = c.open("a screen")
		}
	case c.take("open"):
		made.Open = c.open("a form or a question")
	case c.take("go"):
		made.Go = c.open("a screen")
	default:
		c.fail(c.peek().Place, "act, open or go is missing here")
	}
	c.leaf()
	return made
}

// as reads the component that shows or asks for something, if one is named.
func (c *cursor) as() Name {
	if !c.take("as") {
		return Name{}
	}
	return c.name("a component")
}

func (c *cursor) field(isInRow bool) *Field {
	made := &Field{Place: c.word.Place, Field: c.name("a field"), Label: c.text()}
	made.StartPlace = c.peek().Place
	if isInRow && !c.need("=") {
		return made
	}
	if isInRow || c.take("=") {
		made.Start = c.value()
	}
	if c.take("among") {
		made.Among = &Among{Of: c.name("what was loaded")}
		if c.take(".") {
			made.Among.Field = c.path("a field")
		}
		if c.need("as") {
			made.Among.Show = c.path("the field that is shown")
		}
	}
	made.As = c.as()
	if isInRow && c.need("act") {
		made.Act = c.ask("act")
	}
	c.leaf()
	return made
}

func (c *cursor) paragraph() *Paragraph {
	made := &Paragraph{}
	if c.peek().Kind == tree.Name {
		made.Value = c.value()
		made.As = c.as()
	} else {
		made.Text = c.text()
	}
	c.leaf()
	return made
}

func (c *cursor) load() *Load {
	made := &Load{Name: c.name("a name")}
	if !c.need("=") {
		return made
	}
	made.Place = c.peek().Place
	switch {
	case c.take("load"):
		made.Ask = c.ask("load")
	case c.take("follow"):
		made.Ask = c.ask("follow")
	case c.take("articles"):
		made.Articles = c.text()
	default:
		c.fail(made.Place, "load, follow or articles is missing here")
	}
	c.leaf()
	return made
}
