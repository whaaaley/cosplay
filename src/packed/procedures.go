package packed

import (
	"slices"

	"github.com/whaaaley/cosplay/src/contract"
	"github.com/whaaaley/cosplay/src/program"
	"github.com/whaaaley/cosplay/src/tree"
)

// answers are the bits of docs/file.md.
var answers = map[string]uint32{"NotFound": 1, "Refused": 2, "SignedOut": 4, "AlreadyDone": 8}

// types are the numbers of docs/file.md.
var types = map[string]uint32{"boolean": 0, "time": 1, "id": 2, "text": 3}

// procedure writes one of the contract. It has no place in the program, so what isn't known is named with its contract.
func (p *packing) procedure(one *program.Procedure) []uint32 {
	p.file = one.Domain
	var bits uint32
	for _, answer := range one.Answers {
		bits |= answers[answer]
	}
	return slices.Concat(text(one.Domain), text(one.Name), text(one.Fails), []uint32{way(one), bits}, many(one.Input, p.column), p.gives(one))
}

func way(one *program.Procedure) uint32 {
	if one.Asks == "act" {
		return 1
	}
	return 0
}

func (p *packing) gives(one *program.Procedure) []uint32 {
	if one.Rows == nil {
		if len(one.Gives) == 0 {
			return []uint32{0}
		}
		return append([]uint32{1}, many(one.Gives, p.column)...)
	}
	if len(one.Rows.Fields) > widest {
		p.stop(tree.Place{}, "a row with more than 32 fields, as in "+one.Name+",")
	}
	key := slices.IndexFunc(one.Rows.Fields, func(field contract.Field) bool { return field.Name == one.Rows.Key() })
	if key < 0 {
		p.stop(tree.Place{}, "rows without an id of their own, as in "+one.Name+",")
	}
	return append([]uint32{2, uint32(key), uint32(one.Rows.Limit)}, many(one.Rows.Fields, p.column)...)
}

func (p *packing) column(field contract.Field) []uint32 {
	return append(text(field.Name), p.kind(field.Type, field.Name)...)
}

// kind writes a type. Name is the field it belongs to.
func (p *packing) kind(one contract.Type, name string) []uint32 {
	var optional uint32
	if one.Kind == "optional" {
		one, optional = *one.Item, 1
	}
	number, isKnown := types[one.Kind]
	if !isKnown {
		p.stop(tree.Place{}, "the type "+one.Kind+" of "+name)
	}
	if one.Kind == "text" {
		return []uint32{optional, number, uint32(one.Least), uint32(one.Most)}
	}
	return []uint32{optional, number}
}
