// Package reader turns the text of a file into lines and tokens.
package reader

import (
	"fmt"
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/whaaaley/cosplay/src/tree"
)

var (
	name   = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9]*`)
	number = regexp.MustCompile(`^[0-9]+`)
	text   = regexp.MustCompile(`^"[^"]*"`)
	sign   = regexp.MustCompile(`^(==|!=|[:,.(){}=])`)
)

type reader struct{ mistakes []tree.Mistake }

func (r *reader) wrong(place tree.Place, says string, parts ...any) {
	r.mistakes = append(r.mistakes, tree.Mistake{Place: place, Says: fmt.Sprintf(says, parts...)})
}

// Read gives the lines that begin at the left, each with its block, and every mistake in how they are written.
// A line with a mistake still counts as far as it can be read, so it causes no second one.
func Read(source string) ([]*tree.Line, []tree.Mistake) {
	r := &reader{}
	// Above holds the line that each level would go below. The first stands for the file itself.
	above := []*tree.Line{{}}
	for i, line := range strings.Split(strings.ReplaceAll(source, "\r\n", "\n"), "\n") {
		content := strings.TrimLeft(line, " \t")
		if content == "" || strings.HasPrefix(content, "//") {
			continue
		}
		level := r.level(i+1, line[:len(line)-len(content)], len(above)-1)
		read := &tree.Line{Tokens: r.tokens(content, tree.Place{Line: i + 1, Column: len(line) - len(content) + 1})}
		if len(read.Tokens) == 0 {
			continue
		}
		above = append(above[:level+1], read)
		above[level].Block = append(above[level].Block, read)
	}
	return above[0].Block, r.mistakes
}

// level says how far in a line stands, where deepest is the furthest it may.
func (r *reader) level(line int, indent string, deepest int) int {
	place := tree.Place{Line: line, Column: len(indent) + 1}
	if strings.Contains(indent, "\t") {
		place.Column = strings.Index(indent, "\t") + 1
		r.wrong(place, "a tab can't stand here, so use two spaces for each level")
		return min(strings.Count(indent, "\t"), deepest)
	}
	if len(indent)%2 != 0 {
		r.wrong(place, "a level is two spaces, and here are %d", len(indent))
		return min((len(indent)+1)/2, deepest)
	}
	if level := len(indent) / 2; level <= deepest {
		return level
	}
	r.wrong(place, "nothing above this takes a block here")
	return max(deepest-1, 0)
}

func (r *reader) tokens(rest string, place tree.Place) []tree.Token {
	var read []tree.Token
	take := func(kind tree.Kind, text string, length int) {
		if kind != tree.End {
			read = append(read, tree.Token{Kind: kind, Text: text, Place: place})
		}
		place.Column += utf8.RuneCountInString(rest[:length])
		rest = rest[length:]
	}
	for rest != "" && !strings.HasPrefix(rest, "//") {
		if rest[0] == ' ' {
			take(tree.End, "", 1)
		} else if found := name.FindString(rest); found != "" {
			take(tree.Name, found, len(found))
		} else if found := number.FindString(rest); found != "" {
			take(tree.Number, found, len(found))
		} else if found := text.FindString(rest); found != "" {
			take(tree.Text, found[1:len(found)-1], len(found))
		} else if found := sign.FindString(rest); found != "" {
			take(tree.Sign, found, len(found))
		} else if rest[0] == '"' {
			r.wrong(place, "this text has no end")
			take(tree.Text, rest[1:], len(rest))
		} else {
			_, length := utf8.DecodeRuneInString(rest)
			r.wrong(place, "%s has no meaning here", rest[:length])
			take(tree.End, "", length)
		}
	}
	return read
}
