// Package packed writes a checked program as numbers, for the engine. docs/file.md says how they stand in the file.
package packed

import (
	"encoding/binary"
	"fmt"
	"slices"

	"github.com/whaaaley/cosplay/src/program"
	"github.com/whaaaley/cosplay/src/tree"
)

// mark is what a file begins with: the byte 137, which no text begins with, and the letters cos. So no other file is taken for one.
const mark = 0x736f6389

// version stands behind the mark. It changes with each change of the layout.
const version = 2

// largest is how many numbers a file has at most, which makes one megabyte. engine/hooks/file.ts holds it to the same.
const largest = 262144

// widest is how many fields a row has at most, since each of them is one bit of a right.
const widest = 32

// The kinds of what a press does, and where a value comes from.
const (
	sends uint32 = iota
	opens
	goes
)

const (
	fromParam uint32 = iota
	fromRow
	fromTyped
	fromTurned
	fromLoaded
)

// unknown is thrown where the engine doesn't know something yet.
type unknown tree.Mistake

// packing is one program on its way into the file.
type packing struct {
	procedures []*program.Procedure
	screens    []*program.Screen
	forms      []*program.Form
	// file is the domain that is looked at, for the place of what isn't known.
	file string
	// What the values of the screen or form that is written can name.
	params []*program.Param
	fields []*program.Field
	loads  []*program.Load
}

// Program gives the numbers of a program, or the first thing in it that the engine doesn't know yet.
func Program(made *program.Program) (numbers []uint32, mistake *tree.Mistake) {
	defer func() {
		if found := recover(); found != nil {
			says, isOurs := found.(unknown)
			if !isOurs {
				panic(found)
			}
			whole := tree.Mistake(says)
			numbers, mistake = nil, &whole
		}
	}()
	p := &packing{}
	if made.App != nil {
		p.file = made.App.Name
		p.app(made.App)
	}
	for _, file := range made.Files {
		p.screens = append(p.screens, file.Screens...)
		p.forms = append(p.forms, file.Forms...)
	}
	var screens, forms []uint32
	for _, file := range made.Files {
		p.file = file.Name
		if len(file.CanMiss) > 0 {
			p.stop(file.CanMiss[0].Place, "a value that can be missing, as "+file.CanMiss[0].Text+",")
		}
		for _, part := range file.Parts {
			p.stop(part.Place, "part")
		}
		for _, screen := range file.Screens {
			screens = append(screens, p.screen(screen)...)
		}
		for _, form := range file.Forms {
			forms = append(forms, p.form(form)...)
		}
	}
	// Each procedure gets its place when it is first asked, so they are written last and stand first. Writing one names no other.
	all := slices.Concat([]uint32{mark, version}, many(p.procedures, p.procedure), size(p.screens), screens, size(p.forms), forms)
	if len(all) > largest {
		return nil, &tree.Mistake{Says: fmt.Sprintf("this program takes %d numbers, and a file for the engine has %d at most", len(all), largest)}
	}
	return all, nil
}

// IsBuilt tells whether these bytes are a program that was built.
func IsBuilt(bytes []byte) bool {
	return len(bytes) >= 4 && binary.LittleEndian.Uint32(bytes) == mark
}

// stop ends the packing at something the engine doesn't know yet.
func (p *packing) stop(place tree.Place, what string) {
	says := "the engine doesn't know " + what + " yet"
	if place.Line == 0 {
		says = p.file + ".json: " + says
	}
	panic(unknown{File: p.file, Place: place, Says: says})
}

// without stops at each of these names that stands in the program. The text is the word it stands behind.
func (p *packing) without(name program.Name, what string) {
	if name.Place.Line != 0 {
		p.stop(name.Place, what)
	}
}

func (p *packing) app(file *program.File) {
	if file.App != nil {
		p.stop(file.App.Place, "app")
	}
	if file.Theme != nil {
		p.stop(file.Theme.Place, "theme")
	}
	if len(file.Ready) > 0 {
		p.stop(file.Ready[0].Place, "ready")
	}
}

// procedureAt gives the place of a procedure in the file.
func (p *packing) procedureAt(one *program.Procedure) uint32 {
	at := slices.IndexFunc(p.procedures, func(other *program.Procedure) bool {
		return other.Domain == one.Domain && other.Name == one.Name
	})
	if at < 0 {
		p.procedures = append(p.procedures, one)
		at = len(p.procedures) - 1
	}
	return uint32(at)
}

func size[T any](all []T) []uint32 { return []uint32{uint32(len(all))} }

// many writes a list: how many there are, and each of them.
func many[T any](all []T, write func(T) []uint32) []uint32 {
	numbers := size(all)
	for _, one := range all {
		numbers = append(numbers, write(one)...)
	}
	return numbers
}

func text(says string) []uint32 {
	return many([]rune(says), func(letter rune) []uint32 { return []uint32{uint32(letter)} })
}
