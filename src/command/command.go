// Package command is what stands behind the words check and build.
package command

import (
	"encoding/binary"
	"fmt"
	"io"
	"path/filepath"
	"slices"
	"strings"

	"github.com/whaaaley/cosplay/src/files"
	"github.com/whaaaley/cosplay/src/packed"
)

const usage = `How it is used:

  cosplay check [files, folders]
  cosplay build <program> <file>

check looks for mistakes. build does too, and writes the program into a file for the engine.
`

// The ways it ends, as docs/command.md names them.
const (
	right = iota
	mistaken
	misused
)

// Run does what words ask for, seen from folder, and gives the exit status docs/command.md names.
func Run(folder string, words []string, out, problems io.Writer) int {
	paths, target, ok := read(words)
	if !ok {
		say(problems, usage)
		return misused
	}
	folders, err := files.Folders(folder, paths)
	if err != nil {
		say(problems, err.Error()+"\n")
		return misused
	}
	var found files.Result
	for _, one := range folders {
		if err := found.Check(one); err != nil {
			say(problems, err.Error()+"\n")
			return misused
		}
	}
	if len(found.Mistakes) > 0 {
		say(problems, "%s\n%s in %s\n", strings.Join(found.Mistakes, "\n"), count(len(found.Mistakes), "problem"), count(found.Mistaken, "file"))
		return mistaken
	}
	if target == "" {
		say(out, "%s, no problems\n", count(found.Files, "file"))
		return right
	}
	return build(found, folder, target, out, problems)
}

// build writes the program that was checked into the file called target.
func build(found files.Result, folder, target string, out, problems io.Writer) int {
	numbers, mistake := packed.Program(found.Program)
	if mistake != nil {
		say(problems, "%s\n", files.Told(*mistake))
		return mistaken
	}
	var bytes []byte
	for _, number := range numbers {
		bytes = binary.LittleEndian.AppendUint32(bytes, number)
	}
	path := target
	if !filepath.IsAbs(path) {
		path = filepath.Join(folder, target)
	}
	if err := files.Write(path, target, bytes); err != nil {
		say(problems, "%s\n", err.Error())
		return misused
	}
	say(out, "wrote %s into %s\n", count(len(numbers), "number"), target)
	return right
}

// read gives the files and folders to check, or the folder it runs in, and the file to write when there is one.
func read(words []string) (paths []string, target string, ok bool) {
	if len(words) == 0 || slices.ContainsFunc(words[1:], func(path string) bool { return strings.HasPrefix(path, "-") }) {
		return nil, "", false
	}
	paths = words[1:]
	switch words[0] {
	case "check":
		if len(paths) == 0 {
			paths = []string{"."}
		}
		return paths, "", true
	case "build":
		if len(paths) == 2 && paths[1] != "" {
			return paths[:1], paths[1], true
		}
	}
	return nil, "", false
}

func count(number int, what string) string {
	if number == 1 {
		return "1 " + what
	}
	return fmt.Sprintf("%d %ss", number, what)
}

// say writes what a person reads.
func say(to io.Writer, text string, parts ...any) {
	if len(parts) > 0 {
		text = fmt.Sprintf(text, parts...)
	}
	_, _ = io.WriteString(to, text) // when even this fails, nobody is left to tell
}
