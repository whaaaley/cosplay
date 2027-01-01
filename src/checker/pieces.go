package checker

import (
	"slices"

	"github.com/whaaaley/cosplay/src/program"
)

// shown are the kinds of values that can be put on a screen as they are.
var shown = []string{"text", "number", "boolean", "one", "time"}

// page looks at what stands on one screen.
type page struct {
	*checker
	name   string
	params []*program.Param
	loads  map[string]*program.Load
	names  scope
}

func (p *page) pieces(pieces []program.Piece, names scope) {
	for _, one := range pieces {
		switch {
		case one.Button != nil:
			p.button(one.Button, names)
		case one.Items != nil:
			p.items(one.Items, names)
		case one.Section != nil:
			p.pieces(one.Section.Body, names)
		case one.Paragraph != nil:
			p.paragraph(one.Paragraph, names)
		case one.Picture != nil:
			p.picture(one.Picture.File)
		case one.Article != nil:
			p.article(p.name, *one.Article, p.params)
		case one.If != nil:
			p.pieces(one.If.Body, p.when(one.If, names))
		case one.Use != nil:
			p.places(one.Use, names)
		}
	}
}

// when looks up what an if asks for, and gives the names as they are in its block.
func (p *page) when(one *program.If, names scope) scope {
	value := one.Value
	if canMiss := p.look(value, names); !canMiss {
		if value.Type.Kind != "" || value.Row != nil || value.Answer != nil {
			p.wrong(value.Name.Place, "%s is never missing, so there is nothing to ask", value)
		}
		return names
	}
	if one.IsMissing {
		return names
	}
	return names.with(value.String(), program.Value{Type: present(value.Type), From: value.From})
}

func (c *checker) paragraph(paragraph *program.Paragraph, names scope) {
	value := paragraph.Value
	if value == nil {
		return
	}
	got := c.value(value, names)
	if got.isKnown() && !slices.Contains(shown, got.kind.Kind) {
		c.wrong(value.Name.Place, "a paragraph can't show %s", got)
		return
	}
	c.component(paragraph.As, "value", got.kind.Kind, got.String())
}

func (c *checker) button(button *program.Button, names scope) {
	if button.Act != nil {
		c.ask(button.Act, names, false)
	}
	if button.Open != nil {
		c.opens(button.Open, names)
	}
	if button.Go != nil {
		c.goes(button.Go, names)
	}
	if button.Then != nil {
		c.goes(button.Then, names)
	}
}

func (p *page) items(items *program.Items, names scope) {
	load, isLoaded := p.loads[items.Of.Text]
	var row *program.Procedure
	switch {
	case items.Of.Text == "":
	case !isLoaded && names.has(items.Of.Text):
		p.wrong(items.Of.Place, "%s has no rows", items.Of.Text)
	case !isLoaded:
		p.wrong(items.Of.Place, "nothing here is called %s", items.Of.Text)
	case load.Rows == nil && load.Ask != nil && load.Ask.Procedure != nil:
		p.wrong(items.Of.Place, "%s has no rows", items.Of.Text)
	default:
		items.Load, row = load, load.Rows
	}
	if names.has(items.Item.Text) {
		p.wrong(items.Item.Place, "%s has a meaning here already", items.Item.Text)
	}
	p.component(items.As, "list", "", "")
	p.order(items, row)
	within := names.with(items.Item.Text, program.Value{Row: row, From: program.FromItem})
	if items.Press != nil {
		p.button(items.Press, within)
	}
	for _, cell := range items.Cells {
		switch {
		case cell.Button != nil:
			p.button(cell.Button, within)
			p.tellsRowsApart(cell.Button.Act, row)
		case cell.Column != nil:
			p.column(cell.Column, row)
		case cell.Switch != nil:
			p.turn(cell.Switch, row, within)
			p.tellsRowsApart(cell.Switch.Act, row)
		case cell.Field != nil:
			p.fieldOfRow(cell.Field, within)
			p.tellsRowsApart(cell.Field.Act, row)
		}
	}
}

// order looks at what a list is sorted by and searched in.
func (c *checker) order(items *program.Items, row *program.Procedure) {
	if items.Newest.Text != "" && row != nil {
		if row.Lacks == nil {
			c.wrong(items.Newest.Place, "newest is for articles here, and a loaded list is sorted with sort:")
		} else if kind, ok := c.field(program.Name{Text: "date", Place: items.Newest.Place}, row, ""); ok && kind.Kind != "time" {
			c.wrong(items.Newest.Place, "newest needs a time, and date is %s. A day is written as in 2026-01-31", Shown(kind))
		}
	}
	for _, one := range items.Search {
		if kind, ok := c.field(one, row, ""); ok && present(kind).Kind != "text" {
			c.wrong(one.Place, "search looks in texts, and %s is %s", one.Text, Shown(kind))
		}
	}
	for _, one := range items.Sort {
		kind, ok := c.field(one.Field, row, "")
		switch {
		case !ok:
		case one.IsNewest && present(kind).Kind != "time":
			c.wrong(one.Field.Place, "newest needs a time, and %s is %s", one.Field.Text, Shown(kind))
		case !slices.Contains([]string{"time", "number", "text"}, present(kind).Kind):
			c.wrong(one.Field.Place, "a list can't be sorted by %s", Shown(kind))
		}
	}
}

// tellsRowsApart holds a row that is asked about to an id of its own, since what came of a press belongs to one row.
func (c *checker) tellsRowsApart(act *program.Ask, row *program.Procedure) {
	if act != nil && row != nil && row.Rows.Key() == "" {
		c.wrong(act.Name.Place, "a row of %s has no id of its own, so what came of %s couldn't be told apart", row.Name, act.Name.Text)
	}
}

func (c *checker) column(column *program.Column, row *program.Procedure) {
	kind, ok := c.field(column.Field, row, "")
	if !ok {
		return
	}
	column.Type = kind
	if !slices.Contains(shown, present(kind).Kind) {
		c.wrong(column.Field.Place, "a column can't show %s", Shown(kind))
		return
	}
	c.component(column.As, "value", present(kind).Kind, Shown(kind))
}

func (c *checker) turn(turn *program.Switch, row *program.Procedure, names scope) {
	kind, ok := c.field(turn.Field, row, "")
	if ok && kind.Kind != "boolean" {
		c.wrong(turn.Field.Place, "a switch needs a boolean, and %s is %s", turn.Field.Text, Shown(kind))
	}
	if turn.Act != nil {
		c.ask(turn.Act, names.with(turn.Field.Text, program.Value{Type: kind, From: program.FromNew}), false)
	}
}

func (c *checker) fieldOfRow(field *program.Field, names scope) {
	if field.Act == nil {
		return
	}
	kind := c.asksFor(field, field.Act, nil, names)
	c.ask(field.Act, names.with(field.Field.Text, program.Value{Type: kind, From: program.FromNew}), false)
}
