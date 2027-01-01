package contract

import (
	"slices"
	"strconv"
	"strings"
)

var (
	plain = []string{"boolean", "time", "file"}
	kinds = []string{"text", "number", "id", "secret", "one", "list", "fields", "optional"}
)

func (r *reading) typeAt(place string, n node) Type {
	if name, ok := n.value.(string); ok {
		if !slices.Contains(plain, name) {
			r.wrong(n.at, place, strconv.Quote(name)+" is no type")
		}
		return Type{Kind: name}
	}
	if !n.isObject() || len(n.members) == 0 {
		r.wrong(n.at, place, "needs a type")
		return Type{}
	}
	var found []string
	sound := true
	for _, one := range r.once(place, n) {
		isBound := one.key == "least" || one.key == "most"
		if slices.Contains(kinds, one.key) {
			found = append(found, one.key)
		} else if !isBound {
			r.wrong(one.named, place, strconv.Quote(one.key)+" is no type")
			sound = false
		}
		if _, isList := n.find("list"); isBound && !isList {
			r.wrong(one.named, place, one.key+" belongs to a list")
			sound = false
		}
	}
	if len(found) > 1 {
		r.wrong(n.end, place, strings.Join(found, " and ")+" can't stand in one type")
	}
	if len(found) != 1 || !sound {
		return Type{}
	}
	inner, _ := n.find(found[0])
	if found[0] == "secret" && !r.inInput {
		r.wrong(inner.at, place, "a secret stands in input alone")
		return Type{}
	}
	return r.kindAt(place, found[0], inner, n)
}

func (r *reading) kindAt(place, kind string, inner, whole node) Type {
	made := Type{Kind: kind}
	switch kind {
	case "text":
		made.Least, made.Most = r.limits(place, inner.end, inner.members, `a text needs its shortest and longest length, as in { "text": [1, 200] }`, true)
	case "number":
		made.Least, made.Most = r.limits(place, inner.end, inner.members, `a number needs its smallest and largest, as in { "number": [0, 100] }`, false)
	case "id", "secret":
		made.Table = inner.text()
		if made.Table == "" {
			r.wrong(inner.at, place, kind+" needs the name of a table")
		}
	case "one":
		made.Values = r.names(place, inner)
		if inner.isList() && len(made.Values) == 0 {
			r.wrong(inner.at, place, "one needs at least one value")
		}
	case "list":
		var bounds []member
		for _, key := range []string{"least", "most"} {
			if bound, ok := whole.find(key); ok {
				bounds = append(bounds, member{node: bound})
			}
		}
		made.Least, made.Most = r.limits(place, whole.end, bounds, "a list needs least and most", true)
		item := r.typeAt(place+".list", inner)
		made.Item = &item
	case "fields":
		made.Fields = r.fields(place, inner)
	case "optional":
		item := r.typeAt(place, inner)
		made.Item = &item
	}
	return made
}

// limits gives the smaller and the larger of two limits. End is where the file could still have given one that is missing.
func (r *reading) limits(place string, end int64, pair []member, missing string, isLength bool) (least, most int64) {
	if len(pair) != 2 {
		r.wrong(end, place, missing)
		return 0, 0
	}
	var both [2]int64
	for i, one := range pair {
		limit, size := one.whole()
		if size == notWhole {
			r.wrong(one.at, place, missing)
			return 0, 0
		}
		if size == tooLarge {
			r.wrong(one.at, place, "a limit lies within 9007199254740991 above or below zero")
			return 0, 0
		}
		both[i] = limit
	}
	if isLength && both[0] < 0 {
		r.wrong(pair[0].at, place, "a length is never below 0")
	}
	if both[0] > both[1] {
		r.wrong(max(pair[0].at, pair[1].at), place, "the first limit is larger than the second")
	}
	return both[0], both[1]
}
