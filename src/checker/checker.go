// Package checker finds what is wrong in a program before anything is written, and looks up its names.
package checker

import (
	"fmt"
	"slices"
	"strings"

	"github.com/whaaaley/cosplay/src/contract"
	"github.com/whaaaley/cosplay/src/program"
	"github.com/whaaaley/cosplay/src/tree"
)

// App is the file about the whole app.
const App = "app"

// Contracts holds the contract of each domain. One that is there without a value has mistakes of its own.
type Contracts map[string]*contract.Contract

// Article is a Markdown file: its name without the ending, and what stands on top of it.
type Article struct {
	Name   string
	Fields map[string]string
}

// Beside tells what lies in the folder of the program besides its own files.
type Beside interface {
	HasFile(path string) bool
	// Articles gives the Markdown files of a folder, by the alphabet.
	Articles(folder string) []Article
}

// checker looks at one file. The others are there for what this one takes from them.
type checker struct {
	file      *program.File
	files     map[string]*program.File
	contracts Contracts
	beside    Beside
	// taken holds the procedures of the from lines, and screens the screens this file can lead to.
	// One without a value isn't known, which was said at its line.
	taken   map[string]*program.Procedure
	screens map[string]*program.Screen
	frame   string
	// addresses tells which screen each address leads to, over all files.
	addresses map[string]string
	mistakes  []tree.Mistake
}

func (c *checker) wrong(place tree.Place, says string, parts ...any) {
	c.mistakes = append(c.mistakes, tree.Mistake{Place: place, Says: fmt.Sprintf(says, parts...)})
}

// Check gives the program with its names looked up, or every mistake in it, by file and place.
func Check(files []*program.File, contracts Contracts, beside Beside) (*program.Program, []tree.Mistake) {
	made := &program.Program{Tools: map[string]string{}, App: &program.File{Name: App, Place: tree.Place{Line: 1, Column: 1}}}
	all := map[string]*program.File{}
	for _, file := range files {
		all[file.Name] = file
		if file.Name == App {
			made.App = file
		} else {
			made.Files = append(made.Files, file)
		}
	}
	checkers, addresses := []*checker{}, map[string]string{}
	for _, file := range append([]*program.File{made.App}, made.Files...) {
		c := &checker{file: file, files: all, contracts: contracts, beside: beside, taken: map[string]*program.Procedure{}, screens: map[string]*program.Screen{}, addresses: addresses}
		c.introduce()
		checkers = append(checkers, c)
	}
	// What a screen takes is known in every file by now, so each can lead to the screens of the others.
	frame := checkers[0].app(made.Tools)
	if !slices.ContainsFunc(files, mayShow) {
		at := checkers[0]
		if all[App] == nil && len(checkers) > 1 {
			at = checkers[1]
		}
		at.wrong(tree.Place{Line: 1, Column: 1}, "this program has no screen, so there is nothing to show")
	}
	var mistakes []tree.Mistake
	for _, c := range checkers {
		c.frame = frame
		if c.file != made.App {
			c.domain()
		}
		mistakes = append(mistakes, c.sorted()...)
	}
	return made, mistakes
}

// mayShow tells whether a file has a screen, or a mistake that one may hide behind.
func mayShow(file *program.File) bool {
	return len(file.Screens) > 0 || len(file.Mistakes) > 0
}

func (c *checker) sorted() []tree.Mistake {
	all := append(c.mistakes, c.file.Mistakes...)
	slices.SortStableFunc(all, func(a, b tree.Mistake) int {
		if a.Place.Before(b.Place) {
			return -1
		}
		if b.Place.Before(a.Place) {
			return 1
		}
		return 0
	})
	for i := range all {
		all[i].File = c.file.Name
	}
	return all
}

// introduce looks up what the file takes, and what its screens, forms and parts are handed.
func (c *checker) introduce() {
	for _, screen := range c.file.Screens {
		c.screens[screen.Name.Text] = screen
	}
	for _, from := range c.file.From {
		c.takes(from)
	}
	var params []*program.Param
	for _, one := range c.file.Screens {
		params = append(params, one.Params...)
	}
	for _, one := range c.file.Forms {
		params = append(params, one.Params...)
	}
	for _, one := range c.file.Parts {
		params = append(params, one.Params...)
	}
	for _, one := range params {
		c.param(one)
	}
}

func (c *checker) domain() {
	for _, use := range c.file.Uses {
		c.wrong(use.Place, "use stands in app.cos alone")
	}
	if c.file.App != nil {
		c.wrong(c.file.App.Place, "app stands in app.cos alone")
	}
	if c.file.Theme != nil {
		c.wrong(c.file.Theme.Place, "theme stands in app.cos alone")
	}
	for _, one := range c.file.Ready {
		c.wrong(one.Place, "ready stands in app.cos alone")
	}
	c.namesOnce()
	for _, screen := range c.file.Screens {
		c.screen(screen)
	}
	for _, form := range c.file.Forms {
		c.form(form)
	}
	for _, form := range c.file.Forms {
		// A form that stands in its place has no window of its own that would need a title.
		if form.Whole && form.Heading.Text == "" && (form.IsOpened || !form.IsPlaced) {
			c.wrong(form.Place, "%s needs heading: and a title", form.Name.Text)
		}
	}
}

func (c *checker) takes(from program.From) {
	domain := from.Domain.Text
	if domain == "" {
		return
	}
	offers, hasContract := c.contracts[domain]
	other := c.files[domain]
	if !hasContract && other == nil {
		c.wrong(from.Domain.Place, "there is no %s.json in this folder", domain)
	}
	for _, name := range from.Takes {
		if _, twice := c.taken[name.Text]; twice {
			c.wrong(name.Place, "%s is taken already", name.Text)
			continue
		}
		if offers != nil {
			if at := slices.IndexFunc(offers.Procedures, func(one contract.Procedure) bool { return one.Name == name.Text }); at >= 0 {
				c.taken[name.Text] = &program.Procedure{Procedure: &offers.Procedures[at], Domain: domain}
				if c.file.Name == App {
					c.wrong(name.Place, "app.cos takes only screens, and %s is a procedure", name.Text)
				}
				continue
			}
		}
		if c.takesScreen(name, other) {
			continue
		}
		c.taken[name.Text] = nil
		switch {
		case hasContract && offers == nil, !hasContract && other == nil:
		case other == nil || other == c.file:
			c.wrong(name.Place, "%s isn't in %s.json", name.Text, domain)
		default:
			c.screens[name.Text] = nil
			c.wrong(name.Place, "%s is neither in %s.json nor a screen of %s.cos", name.Text, domain, domain)
		}
	}
}

func (c *checker) takesScreen(name program.Name, other *program.File) bool {
	if other == nil || other == c.file {
		return false
	}
	at := slices.IndexFunc(other.Screens, func(one *program.Screen) bool { return one.Name.Text == name.Text })
	if at < 0 {
		return false
	}
	if c.screens[name.Text] != nil {
		c.wrong(name.Place, "%s is a screen here already", name.Text)
		return true
	}
	c.screens[name.Text] = other.Screens[at]
	return true
}

// namesOnce holds each screen, form, question and part to a name of its own.
func (c *checker) namesOnce() {
	var names []program.Name
	for _, screen := range c.file.Screens {
		names = append(names, screen.Name)
	}
	for _, form := range c.file.Forms {
		names = append(names, form.Name)
	}
	for _, part := range c.file.Parts {
		names = append(names, part.Name)
	}
	slices.SortFunc(names, func(a, b program.Name) int { return a.Place.Line - b.Place.Line })
	lines := map[string]int{}
	for _, name := range names {
		// Written code calls a screen by its name with a capital, so names that differ there alone are one.
		key := strings.ToLower(name.Text)
		if procedure := c.taken[name.Text]; procedure != nil {
			c.wrong(name.Place, "%s is a procedure of %s already", name.Text, procedure.Domain)
		} else if line := lines[key]; line > 0 && name.Text != "" {
			c.wrong(name.Place, "%s is called so already in line %d", name.Text, line)
		}
		if lines[key] == 0 {
			lines[key] = name.Place.Line
		}
	}
}

// param looks up the type of a parameter.
func (c *checker) param(param *program.Param) {
	of, kind := param.Of.Text, param.Kind.Text
	switch {
	case of == "":
	case of == "articles" && kind == "name":
		param.Type = contract.Type{Kind: "article"}
	case kind == "id":
		if !c.knows(of) {
			c.wrong(param.Of.Place, "no procedure here knows a table %s", of)
			return
		}
		param.Type = contract.Type{Kind: "id", Table: of}
	case kind == "row" || kind == "answer":
		c.given(param)
	case kind == "":
		c.wrong(param.Of.Place, "%s is no type", of)
	case c.hasSecret(of, kind):
		param.Type = contract.Type{Kind: "secret", Table: of}
	default:
		c.wrong(param.Kind.Place, "%s.%s is no type", of, kind)
	}
}

// given looks up a parameter that is what a procedure gives.
func (c *checker) given(param *program.Param) {
	procedure, taken := c.taken[param.Of.Text]
	isRow := param.Kind.Text == "row"
	switch {
	case !taken:
		c.wrong(param.Of.Place, "%s isn't taken from a domain", param.Of.Text)
	case procedure == nil:
	case isRow && procedure.Rows == nil:
		c.wrong(param.Of.Place, "%s gives no rows", param.Of.Text)
	case isRow:
		param.Row = procedure
	case procedure.Rows != nil:
		c.wrong(param.Of.Place, "%s gives rows, so it is %s.row", param.Of.Text, param.Of.Text)
	default:
		param.Answer = procedure
	}
}

// hasSecret tells whether a procedure taken here asks for a secret of this table under this name.
func (c *checker) hasSecret(table, name string) bool {
	for _, one := range c.taken {
		if one == nil {
			return true
		}
		if slices.ContainsFunc(one.Input, func(field contract.Field) bool {
			return field.Name == name && field.Type.Kind == "secret" && field.Type.Table == table
		}) {
			return true
		}
	}
	return false
}

// knows tells whether any procedure taken here speaks of a table. When one of them isn't known, nobody can tell.
func (c *checker) knows(table string) bool {
	for _, one := range c.taken {
		if one == nil {
			return true
		}
		fields := append(slices.Clone(one.Input), one.Gives...)
		if one.Rows != nil {
			fields = append(fields, one.Rows.Fields...)
			if one.Rows.Of == table {
				return true
			}
		}
		if slices.ContainsFunc(fields, func(field contract.Field) bool { return speaksOf(field.Type, table) }) {
			return true
		}
	}
	return false
}

func speaksOf(one contract.Type, table string) bool {
	return one.Table == table || one.Item != nil && speaksOf(*one.Item, table) ||
		slices.ContainsFunc(one.Fields, func(field contract.Field) bool { return speaksOf(field.Type, table) })
}
