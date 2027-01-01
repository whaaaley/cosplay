package contract

import (
	"slices"
	"strconv"
	"strings"
)

var (
	ways    = []string{"load", "act", "follow"}
	answers = []string{"NotFound", "Refused", "SignedOut", "AlreadyDone"}
)

func (r *reading) procedure(name string, n node) Procedure {
	made := Procedure{Name: name}
	way, _ := n.find("asks")
	rows, hasRows := n.find("rows")
	gives, hasGives := n.find("gives")
	onlyReads := way.text() == "load" || way.text() == "follow"
	for _, one := range r.once(name, n) {
		place := under(name, one.key)
		if onlyReads && slices.Contains([]string{"adds", "edits", "removes"}, one.key) {
			r.wrong(one.named, place, "a "+way.text()+" writes nothing")
			continue
		}
		switch one.key {
		case "asks":
			made.Asks = one.text()
			if !slices.Contains(ways, made.Asks) {
				r.wrong(one.at, place, strconv.Quote(made.Asks)+" isn't one of load, act and follow")
			}
		case "input":
			made.Input = r.input(place, one.node, hasRows)
		case "gives":
			made.Gives = r.fields(place, one.node)
		case "rows":
			made.Rows = r.rows(place, one.node)
		case "answers":
			made.Answers = r.answers(place, one.node, way.text(), onlyReads)
		case "adds":
			made.Adds = r.names(place, one.node)
		case "removes":
			made.Removes = r.names(place, one.node)
		case "edits":
			for _, table := range r.once(place, one.node) {
				made.Edits = append(made.Edits, Edit{Table: table.key, Fields: r.names(under(place, table.key), table.node)})
			}
		case "fails":
			made.Fails = one.text()
			if strings.TrimSpace(made.Fails) == "" {
				r.wrong(one.at, place, "needs a text for people")
			}
		default:
			r.wrong(one.named, place, "no such key")
		}
	}
	r.needs(name, n, "asks", "fails")
	if hasGives && hasRows {
		r.wrong(max(gives.at, rows.at), name, "gives and rows never stand together")
	}
	if way.text() == "follow" && !hasRows {
		r.wrong(n.end, name, "a follow needs rows")
	}
	return made
}

func (r *reading) input(place string, n node, hasRows bool) []Field {
	if !n.isList() {
		r.wrong(n.at, place, "needs a list")
		return nil
	}
	r.inInput = true
	defer func() { r.inInput = false }()
	var input []Field
	for i, one := range n.members {
		at := place + "[" + strconv.Itoa(i) + "]"
		keys := r.once(at, one.node)
		if !one.isObject() {
			continue
		}
		name, _ := one.find("name")
		if name.text() == "" {
			r.wrong(one.end, at, "name is missing")
		} else {
			at = under(place, name.text())
		}
		made := Field{Name: name.text()}
		for _, key := range keys {
			if key.key == "type" {
				made.Type = r.typeAt(at, key.node)
			} else if key.key != "name" {
				r.wrong(key.named, under(at, key.key), "no such key")
			}
		}
		r.needs(at, one.node, "type")
		if made.Name != "" && slices.ContainsFunc(input, func(other Field) bool { return other.Name == made.Name }) {
			r.wrong(name.at, at, "stands there twice")
		}
		if hasRows && (made.Name == "after" || made.Name == "steps") {
			r.wrong(name.at, at, "whatever has rows takes this by itself")
		}
		input = append(input, made)
	}
	return input
}

func (r *reading) rows(place string, n node) *Rows {
	made := &Rows{}
	for _, one := range r.once(place, n) {
		at := under(place, one.key)
		switch one.key {
		case "of":
			made.Of = one.text()
			if made.Of == "" {
				r.wrong(one.at, at, "needs the name of a table")
			}
		case "fields":
			made.Fields = r.fields(at, one.node)
		case "limit":
			limit, _ := one.whole()
			if limit < 1 {
				r.wrong(one.at, at, "needs a whole number of at least 1")
			}
			made.Limit = limit
		default:
			r.wrong(one.named, at, "no such key")
		}
	}
	r.needs(place, n, "of", "fields", "limit")
	return made
}

func (r *reading) answers(place string, n node, way string, onlyReads bool) []string {
	given := r.names(place, n)
	for _, answer := range given {
		at := n.members[slices.IndexFunc(n.members, func(one member) bool { return one.text() == answer })].at
		if !slices.Contains(answers, answer) {
			r.wrong(at, place, strconv.Quote(answer)+" isn't one of NotFound, Refused, SignedOut and AlreadyDone")
		}
		if onlyReads && answer == "AlreadyDone" {
			r.wrong(at, place, "a "+way+" never gives AlreadyDone")
		}
	}
	return given
}
