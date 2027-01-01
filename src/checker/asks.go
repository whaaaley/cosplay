package checker

import (
	"slices"
	"strings"

	"github.com/whaaaley/cosplay/src/contract"
	"github.com/whaaaley/cosplay/src/program"
)

// scope holds what the names stand for where a value is read. One with an empty type isn't known, which was said already.
// A name with a field behind it, such as link.url, stands there where an if has made sure of it.
type scope map[string]program.Value

// with gives the names and one more.
func (s scope) with(name string, value program.Value) scope {
	more := scope{name: value}
	for key, one := range s {
		if key != name {
			more[key] = one
		}
	}
	return more
}

func (s scope) has(name string) bool {
	_, ok := s[name]
	return ok
}

// ask looks up a procedure and holds what it is asked with to its contract.
func (c *checker) ask(ask *program.Ask, names scope, inQuestion bool) {
	values := c.values(ask.Args, names)
	if ask.Name.Text == "" {
		return
	}
	procedure, taken := c.taken[ask.Name.Text]
	if !taken {
		c.wrong(ask.Name.Place, "%s isn't taken from %s", ask.Name.Text, c.file.Name)
		return
	}
	if procedure == nil {
		return
	}
	if problem := cantAsk(ask.Way, procedure); problem != "" {
		c.wrong(ask.Name.Place, "%s %s", procedure.Name, problem)
		return
	}
	if ask.Way == "act" && procedure.Domain != c.file.Name {
		c.wrong(ask.Name.Place, "%s belongs to %s, so only %s.cosplay can ask it with act", procedure.Name, procedure.Domain, procedure.Domain)
		return
	}
	if len(procedure.Removes) > 0 && !inQuestion {
		c.wrong(ask.Name.Place, "%s removes a row, so it has to be asked from a confirm", procedure.Name)
		return
	}
	ask.Procedure = procedure
	var wants []want
	for _, one := range procedure.Input {
		wants = append(wants, want{name: one.Name, kind: one.Type})
	}
	c.fits(ask.Name, wants, values, ask.Args)
}

// cantAsk says why a procedure can't be asked in this way.
func cantAsk(way string, procedure *program.Procedure) string {
	switch {
	case way == procedure.Asks:
		return ""
	case procedure.Asks == "act":
		return "writes, so it is asked with act"
	case way == "act":
		return "only reads, so it is asked with " + procedure.Asks
	case procedure.Asks == "follow":
		return "streams, so it is asked with follow"
	}
	return "doesn't stream, so it is asked with load"
}

func (c *checker) opens(open *program.Open, names scope) {
	values := c.values(open.Args, names)
	if open.Name.Text == "" {
		return
	}
	open.Form = c.formOf(open.Name.Text)
	if open.Form == nil {
		c.wrong(open.Name.Place, "there is no form or confirm called %s", open.Name.Text)
		return
	}
	open.Form.IsOpened = true
	c.hands(open, open.Form.Params, values)
}

func (c *checker) formOf(name string) *program.Form {
	at := slices.IndexFunc(c.file.Forms, func(one *program.Form) bool { return one.Name.Text == name })
	if at < 0 {
		return nil
	}
	return c.file.Forms[at]
}

// places looks up a form or a part that stands in its place.
func (c *checker) places(open *program.Open, names scope) {
	values := c.values(open.Args, names)
	if open.Name.Text == "" {
		return
	}
	if open.Form = c.formOf(open.Name.Text); open.Form != nil {
		if open.Form.IsQuestion {
			c.wrong(open.Name.Place, "%s is a question, so a button opens it", open.Name.Text)
			return
		}
		open.Form.IsPlaced = true
		c.hands(open, open.Form.Params, values)
		return
	}
	at := slices.IndexFunc(c.file.Parts, func(one *program.Part) bool { return one.Name.Text == open.Name.Text })
	if at < 0 {
		c.wrong(open.Name.Place, "there is no form or part called %s", open.Name.Text)
		return
	}
	open.Part = c.file.Parts[at]
	c.hands(open, open.Part.Params, values)
}

// leads gives the screen with this name, and says so when this file can't lead to one.
func (c *checker) leads(name program.Name) *program.Screen {
	if name.Text == "" {
		return nil
	}
	screen, isHere := c.screens[name.Text]
	if procedure, isTaken := c.taken[name.Text]; !isHere && (!isTaken || procedure != nil) {
		c.wrong(name.Place, "there is no screen called %s", name.Text)
	}
	return screen
}

func (c *checker) goes(open *program.Open, names scope) {
	values := c.values(open.Args, names)
	if open.Screen = c.leads(open.Name); open.Screen != nil {
		c.hands(open, open.Screen.Params, values)
	}
}

// hands holds what is handed over to the parameters.
func (c *checker) hands(open *program.Open, params []*program.Param, values []want) {
	var wants []want
	for _, one := range params {
		wants = append(wants, want{name: one.Name.Text, kind: one.Type, row: one.Row, answer: one.Answer})
	}
	c.fits(open.Name, wants, values, open.Args)
}

// want is what is asked for in one place. Without any of the last three it isn't known, and everything fits.
type want struct {
	name        string
	kind        contract.Type
	row, answer *program.Procedure
}

func (w want) isKnown() bool { return w.row != nil || w.answer != nil || w.kind.Kind != "" }

func (w want) String() string {
	if w.row != nil {
		return w.row.Name + ".row"
	}
	if w.answer != nil {
		return w.answer.Name + ".answer"
	}
	return Shown(w.kind)
}

func (w want) takes(got want) bool {
	if w.row != nil || w.answer != nil || got.row != nil || got.answer != nil {
		return w.row == got.row && w.answer == got.answer
	}
	return holds(w.kind, got.kind)
}

// fits holds the values to what is wanted, one by one.
func (c *checker) fits(name program.Name, wants []want, values []want, args []*program.Value) {
	for i, one := range wants {
		if i >= len(values) {
			c.wrong(name.Place, "%s also needs %s: %s", name.Text, one.name, one)
			continue
		}
		if got := values[i]; got.isKnown() && one.isKnown() && !one.takes(got) {
			c.wrong(args[i].Name.Place, "%s needs %s for %s, and this is %s", name.Text, one, one.name, got)
		}
	}
	if len(values) > len(wants) {
		c.wrong(args[len(wants)].Name.Place, "%s takes %s, and this is one more", name.Text, count(len(wants), "value"))
	}
}

func (c *checker) values(args []*program.Value, names scope) []want {
	var values []want
	for _, one := range args {
		values = append(values, c.value(one, names))
	}
	return values
}

// value looks up a value that has to be there.
func (c *checker) value(one *program.Value, names scope) want {
	canMiss := c.look(one, names)
	if !canMiss {
		return want{kind: one.Type, row: one.Row, answer: one.Answer}
	}
	one.Type = present(one.Type)
	if one.From == program.FromAnswer {
		c.wrong(one.Name.Place, "%s can be missing, so it has to stand below if (%s != Nothing)", one, one)
	} else {
		// In a row, what needs the value isn't there without it.
		c.file.CanMiss = append(c.file.CanMiss, program.Name{Text: one.String(), Place: one.Name.Place})
	}
	return want{kind: one.Type}
}

// look finds out what a value is, and whether it can be missing.
func (c *checker) look(one *program.Value, names scope) bool {
	found, ok := names[one.Name.Text]
	if !ok {
		if one.Name.Text != "" {
			c.wrong(one.Name.Place, "nothing here is called %s", one.Name.Text)
		}
		return false
	}
	one.From = found.From
	if found.From == program.FromList {
		c.wrong(one.Name.Place, "%s is a list, so its rows stand in items", one.Name.Text)
		return false
	}
	if one.Field.Text == "" {
		one.Type, one.Row, one.Answer = found.Type, found.Row, found.Answer
		return false
	}
	one.Type = c.fieldOf(one.Name.Text, found, one.Field)
	if names.has(one.String()) {
		one.Type = present(one.Type)
		return false
	}
	return one.Type.Kind == "optional" || one.Type.Kind != "" && strings.Contains(one.Field.Text, ".")
}

func (c *checker) fieldOf(name string, value program.Value, field program.Name) contract.Type {
	var fields []contract.Field
	switch {
	case value.Row != nil && value.Row.Rows != nil:
		kind, _ := c.field(field, value.Row, name)
		return kind
	case value.Answer != nil:
		fields = value.Answer.Gives
	case value.Type.Kind == "":
		return contract.Type{}
	}
	kind, ok := typeOf(fields, field.Text)
	if !ok {
		c.wrong(field.Place, "%s has no field %s", name, field.Text)
	}
	return kind
}

// field gives the type of a field of a row, and names one that isn't there. What says how the row is called, if it has a name.
func (c *checker) field(name program.Name, row *program.Procedure, what string) (contract.Type, bool) {
	if row == nil || row.Rows == nil || name.Text == "" {
		return contract.Type{}, false
	}
	kind, ok := typeOf(row.Rows.Fields, name.Text)
	if !ok {
		if row.Lacks != nil {
			c.wrong(name.Place, "%s has no %s", row.Lacks(name.Text), name.Text)
			return kind, false
		}
		if what == "" {
			what = "a row of " + row.Name
		}
		c.wrong(name.Place, "%s has no field %s", what, name.Text)
	}
	return kind, ok
}
