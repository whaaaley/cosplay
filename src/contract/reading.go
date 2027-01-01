package contract

import (
	"cmp"
	"slices"
	"strconv"
)

// reading collects the mistakes of one file while it is read.
type reading struct {
	file     string
	mistakes []mistake
	// inInput is true while the types of parameters are read, where alone a secret can stand.
	inInput bool
}

// mistake is one line for whoever wrote the file, and how far into the file it belongs.
type mistake struct {
	at   int64
	line string
}

func (r *reading) wrong(at int64, place, what string) {
	if place != "" {
		what = place + ": " + what
	}
	r.mistakes = append(r.mistakes, mistake{at: at, line: r.file + ": " + what})
}

// lines gives the mistakes in the order they stand in the file.
func (r *reading) lines() []string {
	slices.SortStableFunc(r.mistakes, func(a, b mistake) int { return cmp.Compare(a.at, b.at) })
	var lines []string
	for _, one := range r.mistakes {
		lines = append(lines, one.line)
	}
	return lines
}

// once gives the entries of an object, each key only the first time, and names those that come again.
func (r *reading) once(place string, n node) []member {
	if !n.isObject() {
		r.wrong(n.at, place, "needs an object")
		return nil
	}
	var kept []member
	for _, one := range n.members {
		if slices.ContainsFunc(kept, func(other member) bool { return other.key == one.key }) {
			r.wrong(one.named, under(place, one.key), "stands there twice")
			continue
		}
		kept = append(kept, one)
	}
	return kept
}

// needs names each of these keys that an object lacks.
func (r *reading) needs(place string, n node, keys ...string) {
	for _, key := range keys {
		if _, ok := n.find(key); !ok && n.isObject() {
			r.wrong(n.end, place, key+" is missing")
		}
	}
}

// names gives a list of texts, and names those that are empty, no text or there twice.
func (r *reading) names(place string, n node) []string {
	if !n.isList() {
		r.wrong(n.at, place, "needs a list")
		return nil
	}
	var names []string
	for _, one := range n.members {
		name := one.text()
		if name == "" {
			r.wrong(one.at, place, "needs a name for each entry")
		} else if slices.Contains(names, name) {
			r.wrong(one.at, place, strconv.Quote(name)+" stands there twice")
		} else {
			names = append(names, name)
		}
	}
	return names
}

func (r *reading) fields(place string, n node) []Field {
	var fields []Field
	for _, one := range r.once(place, n) {
		fields = append(fields, Field{Name: one.key, Type: r.typeAt(under(place, one.key), one.node)})
	}
	return fields
}

func under(place, key string) string {
	if place == "" {
		return key
	}
	return place + "." + key
}
