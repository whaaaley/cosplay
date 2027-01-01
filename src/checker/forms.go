package checker

import (
	"slices"
	"strings"

	"github.com/whaaaley/cosplay/src/contract"
	"github.com/whaaaley/cosplay/src/program"
)

func (c *checker) form(form *program.Form) {
	loads, names := c.loads(form.Loads, c.params(form.Params))
	for _, one := range form.Paragraphs {
		c.paragraph(one, names)
	}
	if form.Button == nil || form.Button.Act == nil {
		if form.Whole {
			c.wrong(form.Place, "%s needs one button with act", form.Name.Text)
		}
		return
	}
	given := names
	for _, field := range form.Fields {
		if names.has(field.Field.Text) {
			c.wrong(field.Field.Place, "%s has a meaning here already", field.Field.Text)
			continue
		}
		kind := c.asksFor(field, form.Button.Act, loads, given)
		names = names.with(field.Field.Text, program.Value{Type: kind, From: program.FromField})
	}
	c.ask(form.Button.Act, names, form.IsQuestion)
	if form.Button.Then != nil {
		c.goes(form.Button.Then, given)
	}
}

// asksFor looks at a field of what is asked, and gives the type of what comes out of it.
func (c *checker) asksFor(field *program.Field, ask *program.Ask, loads map[string]*program.Load, names scope) contract.Type {
	procedure := c.taken[ask.Name.Text]
	if procedure == nil || procedure.Asks != "act" || field.Field.Text == "" {
		return contract.Type{}
	}
	kind, ok := typeOf(procedure.Input, field.Field.Text)
	if !ok {
		c.wrong(field.Field.Place, "%s asks for nothing called %s", procedure.Name, field.Field.Text)
		return kind
	}
	field.Type = kind
	chosen := present(kind)
	if chosen.Kind == "list" {
		chosen = *chosen.Item
	}
	switch {
	case chosen.Kind == "id" && field.Among == nil:
		c.wrong(field.Field.Place, "%s is %s, so it needs among and the rows to choose from", field.Field.Text, Shown(kind))
	case chosen.Kind == "id":
		c.among(field, chosen, loads)
	case field.Among != nil:
		c.wrong(field.Among.Of.Place, "%s is %s, so there is nothing to choose", field.Field.Text, Shown(kind))
	case !slices.Contains(shown, present(kind).Kind):
		c.wrong(field.Field.Place, "a field can't ask for %s", Shown(kind))
	}
	if field.Start != nil {
		if got := c.start(field, names); got.isKnown() && !(want{kind: kind}).takes(got) {
			c.wrong(field.Start.Name.Place, "%s needs %s, and this is %s", field.Field.Text, Shown(kind), got)
		}
	}
	c.component(field.As, "field", present(kind).Kind, Shown(kind))
	return kind
}

// start looks up what a field begins with. In a form a value that is missing begins it empty. In a row the field isn't there without it.
func (c *checker) start(field *program.Field, names scope) want {
	if field.Act != nil {
		return c.value(field.Start, names)
	}
	c.look(field.Start, names)
	field.Start.Type = present(field.Start.Type)
	return want{kind: field.Start.Type, row: field.Start.Row, answer: field.Start.Answer}
}

// among looks at the rows one can choose from: each needs an id of the table that is wanted, and the field that is shown.
func (c *checker) among(field *program.Field, wanted contract.Type, loads map[string]*program.Load) {
	among := field.Among
	load, isLoaded := loads[among.Of.Text]
	if !isLoaded {
		if among.Of.Text != "" {
			c.wrong(among.Of.Place, "no const here is called %s", among.Of.Text)
		}
		return
	}
	among.Load = load
	if load.Rows == nil {
		if load.Ask != nil && load.Ask.Procedure != nil {
			c.wrong(among.Of.Place, "%s has no rows", among.Of.Text)
		}
		return
	}
	what, fields, key := among.Of.Text, load.Rows.Rows.Fields, load.Rows.Rows.Key()
	if among.Field.Text != "" {
		what += "." + among.Field.Text
		opened, ok := c.field(among.Field, load.Rows, "")
		if !ok {
			return
		}
		fields, key = present(opened).Fields, "id"
	}
	id, hasID := typeOf(fields, key)
	switch {
	case !hasID || id.Kind != "id":
		c.wrong(among.Of.Place, "a row of %s has no id of its own to choose by", what)
		return
	case id.Table != wanted.Table:
		c.wrong(among.Of.Place, "%s needs %s, and this is %s", field.Field.Text, Shown(wanted), Shown(id))
		return
	}
	kind, ok := typeOf(fields, among.Show.Text)
	switch {
	case among.Show.Text == "":
	case !ok:
		c.wrong(among.Show.Place, "%s has no field %s", what, among.Show.Text)
	case !slices.Contains(shown, present(kind).Kind) || strings.Contains(among.Show.Text, "."):
		c.wrong(among.Show.Place, "a choice can't show %s", Shown(kind))
	}
}
