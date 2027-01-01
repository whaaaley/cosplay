package checker

import (
	"regexp"
	"slices"
	"strings"

	"github.com/whaaaley/cosplay/src/layer"
	"github.com/whaaaley/cosplay/src/program"
)

var hole = regexp.MustCompile(`\{([^}]*)\}`)

func (c *checker) params(params []*program.Param) scope {
	names := scope{}
	for _, one := range params {
		if names.has(one.Name.Text) {
			c.wrong(one.Name.Place, "%s stands there twice", one.Name.Text)
		}
		names[one.Name.Text] = program.Value{Type: one.Type, Row: one.Row, Answer: one.Answer, From: program.FromParam}
	}
	return names
}

func (c *checker) screen(screen *program.Screen) {
	names := c.params(screen.Params)
	if screen.Whole && screen.At.Text == "" {
		c.wrong(screen.Place, "%s needs at: and its address", screen.Name.Text)
	}
	c.address(screen.Name.Text, screen.At, screen.Params)
	frame := c.frame
	if c.layout(screen.Layout) {
		frame = screen.Layout.Text
	}
	if screen.AsidePlace.Line > 0 && !frameOf(frame).Has("aside") {
		c.wrong(screen.AsidePlace, "the frame %s has no aside", frame)
	}
	on := &page{checker: c, name: screen.Name.Text, params: screen.Params}
	on.loads, on.names = c.loads(screen.Loads, names)
	on.pieces(screen.Main, on.names)
	on.pieces(screen.Aside, on.names)
	all := program.Pieces(slices.Concat(screen.Main, screen.Aside))
	bringsTitle := slices.ContainsFunc(all, func(one program.Piece) bool {
		return one.Article != nil || one.Use != nil && one.Use.Part != nil
	})
	if screen.Whole && screen.Heading.Text == "" && !bringsTitle {
		c.wrong(screen.Place, "%s needs heading: and a title", screen.Name.Text)
	}
	c.answers(screen, all)
}

// loads looks up what is asked for first, and gives it by its name, with the names that stand for it.
func (c *checker) loads(loads []*program.Load, names scope) (map[string]*program.Load, scope) {
	known, all := map[string]*program.Load{}, names
	for _, load := range loads {
		if all.has(load.Name.Text) {
			c.wrong(load.Name.Place, "%s has a meaning here already", load.Name.Text)
		}
		known[load.Name.Text] = load
		value := program.Value{From: program.FromAnswer}
		switch {
		case load.Ask != nil:
			c.ask(load.Ask, names, false)
			if procedure := load.Ask.Procedure; procedure != nil && procedure.Rows != nil {
				load.Rows, value.From = procedure, program.FromList
			} else {
				value.Answer = procedure
			}
		case load.Articles.Text != "":
			load.Rows, value.From = c.articles(load), program.FromList
		}
		all = all.with(load.Name.Text, value)
	}
	return known, all
}

// address holds an address to the parameters: each of them stands in it, and nothing else.
func (c *checker) address(name string, at program.Name, params []*program.Param) {
	if at.Text == "" {
		return
	}
	if !strings.HasPrefix(at.Text, "/") {
		c.wrong(at.Place, "an address begins with /")
		return
	}
	holes := c.holes(name, at, params)
	if says := unroutable(at.Text); says != "" {
		c.wrong(at.Place, "%s", says)
		return
	}
	for _, param := range params {
		if !slices.Contains(holes, param.Name.Text) {
			c.wrong(at.Place, "the address lacks {%s}", param.Name.Text)
		}
		if kind := param.Kind.Text; kind == "row" || kind == "answer" {
			c.wrong(param.Name.Place, "%s can't stand in an address, so take its id", map[string]string{"row": "a row", "answer": "an answer"}[kind])
		}
	}
	// Some routers don't tell capitals apart, and none tells how a parameter is called.
	shape := strings.ToLower(hole.ReplaceAllString(at.Text, "{}"))
	if other := c.addresses[shape]; other != "" {
		c.wrong(at.Place, "%s leads to %s already", at.Text, other)
		return
	}
	c.addresses[shape] = name
}

// A part of an address is a parameter, or made of signs that every router and every browser takes as they are.
var (
	whole = regexp.MustCompile(`^\{[^}]*\}$`)
	other = regexp.MustCompile(`[^A-Za-z0-9_.~-]`)
)

// unroutable says why not every framework could find a screen at an address, or nothing when each can.
func unroutable(address string) string {
	if address == "/" {
		return ""
	}
	seen := map[string]bool{}
	for part := range strings.SplitSeq(address[1:], "/") {
		one := hole.FindString(part)
		switch {
		case part == "":
			return "an address has something between two /, and doesn't end in one"
		case part == "." || part == "..":
			return "browsers take " + part + " out of an address, so nobody gets there"
		case seen[one]:
			return one + " stands in the address twice"
		case one != "" && !whole.MatchString(part):
			return one + " has to fill its part of the address, as in /lists/" + one
		case one == "" && other.MatchString(part):
			return other.FindString(part) + " can't stand in an address. Letters from a to z, digits, and - _ . ~ can"
		}
		seen[one] = one != ""
	}
	return ""
}

// holes gives the parameters that stand in a text, and names each that isn't there.
func (c *checker) holes(name string, text program.Name, params []*program.Param) []string {
	var holes []string
	for _, found := range hole.FindAllStringSubmatch(text.Text, -1) {
		holes = append(holes, found[1])
		if !slices.ContainsFunc(params, func(one *program.Param) bool { return one.Name.Text == found[1] }) {
			c.wrong(text.Place, "%s has no parameter %s", name, found[1])
		}
	}
	return holes
}

// answers holds each on to what can really come. When something that is asked for isn't known, nobody can tell.
func (c *checker) answers(screen *program.Screen, all []program.Piece) {
	can, isKnown := []string{}, true
	for _, load := range screen.Loads {
		if load.Ask == nil {
			continue
		}
		if load.Ask.Procedure == nil {
			isKnown = false
			continue
		}
		can = append(can, load.Ask.Procedure.Answers...)
	}
	for _, one := range all {
		if one.Article != nil && hole.MatchString(one.Article.Text) {
			can = append(can, "NotFound")
		}
	}
	names := []string{"NotFound", "Refused", "SignedOut"}
	seen := map[string]bool{}
	for _, on := range screen.On {
		answer := on.Answer
		switch {
		case answer.Text == "":
		case !slices.Contains(names, answer.Text):
			c.wrong(answer.Place, "%s is no answer that can stand here. %s", answer.Text, there(names))
		case seen[answer.Text]:
			c.wrong(answer.Place, "%s stands there twice", answer.Text)
		case isKnown && !slices.Contains(can, answer.Text):
			c.wrong(answer.Place, "nothing this screen asks for answers %s", answer.Text)
		}
		seen[answer.Text] = true
	}
}

// component tells whether a component was named that exists for this, and that shows such a value.
func (c *checker) component(name program.Name, what, kind, shown string) {
	if name.Text == "" {
		return
	}
	var all []string
	for _, one := range layer.Components(what) {
		if one.Name == name.Text {
			if one.Shows != "" && kind != "" && kind != one.Shows {
				c.wrong(name.Place, "%s shows a %s, and this is %s", name.Text, one.Shows, shown)
			}
			return
		}
		all = append(all, one.Name)
	}
	c.wrong(name.Place, "there is no component %s here. %s", name.Text, there(all))
}
