package packed

import (
	"slices"

	"github.com/whaaaley/cosplay/src/contract"
	"github.com/whaaaley/cosplay/src/program"
)

func (p *packing) form(one *program.Form) []uint32 {
	p.params, p.fields, p.loads = one.Params, one.Fields, nil
	if len(one.Loads) > 0 {
		p.stop(one.Loads[0].Place, "a load in a form")
	}
	if len(one.Paragraphs) > 0 {
		p.stop(one.Paragraphs[0].Text.Place, "paragraph in a form")
	}
	fields := many(one.Fields, func(field *program.Field) []uint32 {
		p.without(field.As, field.As.Text)
		if field.Among != nil {
			p.stop(field.Place, "among")
		}
		kind := field.Type
		if kind.Kind == "optional" {
			kind = *kind.Item
		}
		if kind.Kind != "text" {
			p.stop(field.Place, "a field for the type "+kind.Kind)
		}
		start := []uint32{0}
		if field.Start != nil {
			start = append([]uint32{1}, p.value(field.Start, nil)...)
		}
		return slices.Concat(text(field.Field.Text), text(field.Label.Text), p.kind(field.Type, field.Field.Text), start)
	})
	var question uint32
	if one.IsQuestion {
		question = 1
	}
	return slices.Concat(text(one.Name.Text), text(one.Heading.Text), []uint32{question}, fields, p.button(one.Button, nil))
}

// button writes one of a screen or a form, or of a row when rows gives those.
func (p *packing) button(one *program.Button, rows *program.Procedure) []uint32 {
	label := text(one.Label.Text)
	if one.Act != nil {
		then := []uint32{0}
		if one.Then != nil {
			then = append([]uint32{1}, p.lead(one.Then, rows)...)
		}
		asked := append([]uint32{sends, p.procedureAt(one.Act.Procedure)}, p.values(one.Act.Args, rows)...)
		return slices.Concat(label, right(one.Act.Procedure, rows), asked, then)
	}
	if one.Open != nil {
		return slices.Concat(label, right(one.Open.Form.Button.Act.Procedure, rows), []uint32{opens}, p.lead(one.Open, rows))
	}
	return slices.Concat(label, []uint32{0, 0, goes}, p.lead(one.Go, rows))
}

// lead writes where something leads, and the values it takes along.
func (p *packing) lead(one *program.Open, rows *program.Procedure) []uint32 {
	var at int
	if one.Form != nil {
		at = slices.Index(p.forms, one.Form)
	} else {
		at = slices.Index(p.screens, one.Screen)
	}
	return append([]uint32{uint32(at)}, p.values(one.Args, rows)...)
}

// right says what has to be open in a row for a procedure: the fields it changes, and whether it removes the row.
func right(asked, rows *program.Procedure) []uint32 {
	if rows == nil {
		return []uint32{0, 0}
	}
	var fields, removes uint32
	for _, edit := range asked.Edits {
		for _, name := range edit.Fields {
			if at := placeIn(rows.Rows.Fields, name); edit.Table == rows.Rows.Of && at >= 0 {
				fields |= 1 << at
			}
		}
	}
	if slices.Contains(asked.Removes, rows.Rows.Of) {
		removes = 1
	}
	return []uint32{fields, removes}
}

func placeIn(fields []contract.Field, name string) int {
	return slices.IndexFunc(fields, func(field contract.Field) bool { return field.Name == name })
}

// values writes what is handed over. Rows gives the row that a press stands in, if it stands in one.
func (p *packing) values(all []*program.Value, rows *program.Procedure) []uint32 {
	return many(all, func(one *program.Value) []uint32 { return p.value(one, rows) })
}

func (p *packing) value(one *program.Value, rows *program.Procedure) []uint32 {
	switch one.From {
	case program.FromParam:
		at := slices.IndexFunc(p.params, func(param *program.Param) bool { return param.Name.Text == one.Name.Text })
		if p.params[at].Answer != nil {
			return []uint32{fromParam, uint32(at), p.deeper(one, p.params[at].Answer.Gives)}
		}
		return []uint32{fromParam, uint32(at), p.deeper(one, fieldsOf(p.params[at].Row))}
	case program.FromItem:
		return []uint32{fromRow, 0, p.deeper(one, fieldsOf(rows))}
	case program.FromField:
		at := slices.IndexFunc(p.fields, func(field *program.Field) bool { return field.Field.Text == one.Name.Text })
		return []uint32{fromTyped, uint32(at), 0}
	case program.FromNew:
		return []uint32{fromTurned, 0, 0}
	case program.FromAnswer:
		if rows != nil {
			p.stop(one.Name.Place, "a loaded value in a row, as "+one.String()+",")
		}
		at := slices.IndexFunc(p.loads, func(load *program.Load) bool { return load.Name.Text == one.Name.Text })
		return []uint32{fromLoaded, uint32(at), p.deeper(one, p.loads[at].Ask.Procedure.Gives)}
	case program.FromList:
	}
	p.stop(one.Name.Place, "a list as a value, as "+one.String()+",")
	return nil
}

// fieldsOf gives the fields of a row, and none for what is no row.
func fieldsOf(rows *program.Procedure) []contract.Field {
	if rows == nil {
		return nil
	}
	return rows.Rows.Fields
}

// deeper gives one more than the place of a field in what a name stands for, and 0 for the name alone.
func (p *packing) deeper(one *program.Value, fields []contract.Field) uint32 {
	if one.Field.Text == "" {
		return 0
	}
	return p.fieldAt(one.Field, fields) + 1
}
