// Package command is what stands behind the word check.
package command

import (
	"fmt"
	"io"
	"slices"
	"strings"

	"github.com/whaaaley/cosplay/src/files"
)

const usage = `How it is used:

  cosplay check [files, folders]

check looks for mistakes.
`

// The ways it ends, as docs/command.md names them.
const (
	right = iota
	mistaken
	misused
)

// Run does what words ask for, seen from folder, and gives the exit status docs/command.md names.
func Run(folder string, words []string, out, problems io.Writer) int {
	paths, ok := read(words)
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
	say(out, "%s, no problems\n", count(found.Files, "file"))
	return right
}

// read gives the files and folders that stand behind check, or the folder it runs in.
func read(words []string) ([]string, bool) {
	if len(words) == 0 || words[0] != "check" {
		return nil, false
	}
	paths := words[1:]
	if slices.ContainsFunc(paths, func(path string) bool { return strings.HasPrefix(path, "-") }) {
		return nil, false
	}
	if len(paths) == 0 {
		return []string{"."}, true
	}
	return paths, true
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
