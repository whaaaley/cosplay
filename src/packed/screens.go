package packed

import (
	"slices"
	"strings"

	"github.com/whaaaley/cosplay/src/program"
)

func (p *packing) screen(one *program.Screen) []uint32 {
	p.params, p.fields = one.Params, nil
	p.without(one.Who, "who")
	p.without(one.Layout, "layout")
	if len(one.Aside) > 0 {
		p.stop(one.AsidePlace, "aside")
	}
	loads := many(one.Loads, func(load *program.Load) []uint32 {
		if load.Ask == nil {
			p.stop(load.Place, "articles")
		}
		if load.Ask.Way != "load" {
			p.stop(load.Place, load.Ask.Way)
		}
		if load.Ask.Procedure.Rows == nil {
			p.stop(load.Ask.Name.Place, "a load that gives no rows")
		}
		return append([]uint32{p.procedureAt(load.Ask.Procedure)}, p.values(load.Ask.Args, nil)...)
	})
	says := many(one.On, func(on program.On) []uint32 { return append([]uint32{answers[on.Answer.Text]}, text(on.Says.Text)...) })
	things := many(one.Main, func(piece program.Piece) []uint32 { return p.thing(one, piece) })
	return slices.Concat(text(one.Name.Text), p.address(one), text(one.Heading.Text), many(one.Params, p.param), loads, says, things)
}

func (p *packing) param(one *program.Param) []uint32 {
	return append(text(one.Name.Text), p.kind(one.Type, one.Name.Text)...)
}

// address writes the parts between the braces and around them.
func (p *packing) address(one *program.Screen) []uint32 {
	var parts [][]uint32
	rest := one.At.Text
	for rest != "" {
		before, after, isParam := strings.Cut(rest, "{")
		if before != "" {
			parts = append(parts, append([]uint32{0}, text(before)...))
		}
		if !isParam {
			break
		}
		name, behind, _ := strings.Cut(after, "}")
		at := slices.IndexFunc(one.Params, func(param *program.Param) bool { return param.Name.Text == name })
		parts = append(parts, []uint32{1, uint32(at)})
		rest = behind
	}
	return many(parts, func(part []uint32) []uint32 { return part })
}

func (p *packing) thing(screen *program.Screen, piece program.Piece) []uint32 {
	switch {
	case piece.Button != nil:
		return append([]uint32{0}, p.button(piece.Button, nil)...)
	case piece.Items != nil:
		return append([]uint32{1}, p.items(screen, piece.Items)...)
	case piece.Section != nil && piece.Section.IsCard:
		p.stop(piece.Place, "card")
	case piece.Section != nil:
		p.stop(piece.Place, "section")
	case piece.Paragraph != nil:
		p.stop(piece.Place, "paragraph")
	case piece.Picture != nil:
		p.stop(piece.Place, "picture")
	case piece.Article != nil:
		p.stop(piece.Place, "article")
	case piece.If != nil:
		p.stop(piece.Place, "if")
	default:
		p.stop(piece.Place, "a form in its place")
	}
	return nil
}

func (p *packing) items(screen *program.Screen, one *program.Items) []uint32 {
	p.without(one.Newest, "newest")
	p.without(one.As, one.As.Text)
	if len(one.Search) > 0 {
		p.stop(one.Search[0].Place, "search")
	}
	if len(one.Sort) > 0 {
		p.stop(one.Sort[0].Field.Place, "sort")
	}
	if one.Press != nil {
		p.stop(one.Press.Label.Place, "press")
	}
	empty := one.Empty.Text
	if empty == "" {
		empty = "Nothing here."
	}
	rows := one.Load.Ask.Procedure
	cells := many(one.Cells, func(cell program.Cell) []uint32 { return p.cell(cell, rows) })
	return slices.Concat([]uint32{uint32(slices.Index(screen.Loads, one.Load))}, text(empty), cells)
}

func (p *packing) cell(cell program.Cell, rows *program.Procedure) []uint32 {
	switch {
	case cell.Column != nil:
		p.without(cell.Column.As, cell.Column.As.Text)
		return slices.Concat([]uint32{0}, text(cell.Column.Label.Text), []uint32{p.fieldAt(cell.Column.Field, rows)})
	case cell.Switch != nil:
		one := cell.Switch
		asked := append([]uint32{p.procedureAt(one.Act.Procedure)}, p.values(one.Act.Args, rows)...)
		return slices.Concat([]uint32{1}, text(one.Label.Text), []uint32{p.fieldAt(one.Field, rows)}, right(one.Act.Procedure, rows), asked)
	case cell.Button != nil:
		return append([]uint32{2}, p.button(cell.Button, rows)...)
	}
	p.stop(cell.Field.Place, "a field in a row")
	return nil
}

// fieldAt gives the place of a field in the row.
func (p *packing) fieldAt(name program.Name, rows *program.Procedure) uint32 {
	at := placeIn(rows, name.Text)
	if at < 0 {
		p.stop(name.Place, "a field of a row that was opened, as "+name.Text+",")
	}
	return uint32(at)
}
