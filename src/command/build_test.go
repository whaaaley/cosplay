package command_test

import (
	"encoding/binary"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// packed builds a program and gives the numbers of its file.
func packed(t *testing.T, folder string) []uint32 {
	t.Helper()
	target := filepath.Join(t.TempDir(), "made.program")
	out, problems, status := run(folder, "build", ".", target)
	if status != 0 || problems != "" {
		t.Fatalf("got %d, %q and %s", status, out, problems)
	}
	bytes, err := os.ReadFile(target)
	if err != nil {
		t.Fatal(err)
	}
	numbers := make([]uint32, len(bytes)/4)
	for i := range numbers {
		numbers[i] = binary.LittleEndian.Uint32(bytes[i*4:])
	}
	return numbers
}

func TestBuildWritesTheFile(t *testing.T) {
	target := filepath.Join(t.TempDir(), "todo.program")
	out, problems, status := run(example, "build", ".", target)
	about, err := os.Stat(target)
	if err != nil || status != 0 || problems != "" {
		t.Fatalf("got %d, %q and %v", status, problems, err)
	}
	if want := "wrote " + count(about.Size()/4) + " numbers into " + target + "\n"; out != want {
		t.Errorf("got %q, want %q", out, want)
	}
	numbers := packed(t, example)
	if numbers[0] != 0x736f6389 || numbers[1] != 2 || numbers[2] != 4 {
		t.Errorf("it begins with %v, and not with the mark, version 2 and four procedures", numbers[:3])
	}
}

func count(number int64) string {
	var digits string
	for ; number > 0; number /= 10 {
		digits = string(rune('0'+number%10)) + digits
	}
	return digits
}

// Tools are for the glue, so another one leaves the file as it is.
func TestTheFileNamesNoTool(t *testing.T) {
	app := contents(t, example)["app.cos"]
	for _, pair := range [][2]string{{"vue", "react"}, {"viewport", "bootstrap"}, {"tanstack", "swr"}, {"trpc", "json"}} {
		if strings.Count(app, "use "+pair[0]+" for") != 1 {
			t.Fatalf("%s isn't used exactly once", pair[0])
		}
		app = strings.Replace(app, "use "+pair[0]+" for", "use "+pair[1]+" for", 1)
	}
	before, after := packed(t, example), packed(t, program(t, map[string]string{"app.cos": app}))
	if !slices.Equal(before, after) {
		t.Errorf("other tools made another file, of %d and not %d numbers", len(after), len(before))
	}
}

// Each word the engine doesn't know yet is named with its place, and nothing is written.
func TestBuildNamesWhatTheEngineDoesNotKnow(t *testing.T) {
	const todos = "todos.cos"
	for _, try := range []struct{ old, with, mark, what string }{
		{"  heading: \"To-dos\"\n", "  heading: \"To-dos\"\n  who: anyone\n", "who: |anyone", "who"},
		{"  heading: \"To-dos\"\n", "  heading: \"To-dos\"\n  layout: plain\n", "layout: |plain", "layout"},
		{"empty: \"Nothing to do.\"\n", "empty: \"Nothing to do.\"\n      search: title\n", "search: |title", "search"},
		{"empty: \"Nothing to do.\"\n", "empty: \"Nothing to do.\"\n      sort: title\n", "sort: |title", "sort"},
		{"  main\n", "  main\n    section \"More\"\n      button \"New\" open writeTodo(inside)\n", "|section \"More\"", "section"},
		{"field title \"To-do\"", "field title \"To-do\" as textArea", "as |textArea", "textArea"},
	} {
		text := swapped(t, todos, try.old, try.with)
		folder := program(t, map[string]string{todos: text})
		if _, problems, status := run(folder, "check"); status != 0 {
			t.Fatalf("%s: the program is wrong: %s", try.what, problems)
		}
		out, problems, status := run(folder, "build", ".", "made.program")
		want := todos + ":" + placeOf(t, text, try.mark) + ": the engine doesn't know " + try.what + " yet\n"
		if out != "" || status != 1 || problems != want {
			t.Errorf("%s: got %d, %q and %q, want %q", try.what, status, out, problems, want)
		}
		if _, err := os.Stat(filepath.Join(folder, "made.program")); !os.IsNotExist(err) {
			t.Errorf("%s: something was written", try.what)
		}
	}
}

// The same for a screen about one thing.
func TestBuildNamesWhatTheEngineDoesNotKnowOfOneThing(t *testing.T) {
	const contract = `{"version": 1, "procedures": {
  "getNote": {"asks": "load", "input": [{"name": "id", "type": {"id": "Note"}}], "gives": {"id": {"id": "Note"}, "at": "time"}, "answers": [], "fails": "No."},
  "ping": {"asks": "load", "input": [{"name": "id", "type": {"id": "Note"}}], "answers": [], "fails": "No."},
  "listNotes": {"asks": "load", "input": [], "rows": {"of": "Note", "limit": 9, "fields": {"id": {"id": "Note"}}}, "answers": [], "fails": "No."},
  "hideNote": {"asks": "act", "input": [{"name": "id", "type": {"id": "Note"}}], "answers": [], "edits": {"Note": ["hidden"]}, "fails": "No."}
}}`
	for _, try := range []struct{ load, main, mark, what string }{
		{"load getNote(id)", "paragraph note.at", "paragraph |note.at", "a paragraph of a time"},
		{"load getNote(id)", "items one of notes\n      button \"Hide\" act hideNote(note.id)", "hideNote(|note.id)", "a loaded value in a row, as note.id,"},
		{"load ping(id)", "button \"Hide\" act hideNote(id)", "load |ping(id)", "a load that gives nothing"},
	} {
		text := "from notes take { getNote, ping, listNotes, hideNote }\n\nscreen page(id: Note.id)\n  at: \"/{id}\"\n  heading: \"Note\"\n\n  const note = " + try.load + "\n  const notes = load listNotes()\n\n  main\n    " + try.main + "\n"
		folder := program(t, map[string]string{"todos.cos": "", "todos.json": "", "notes.cos": text, "notes.json": contract})
		if _, problems, status := run(folder, "check"); status != 0 {
			t.Fatalf("%s: the program is wrong: %s", try.what, problems)
		}
		_, problems, status := run(folder, "build", ".", "made.program")
		if want := "notes.cos:" + placeOf(t, text, try.mark) + ": the engine doesn't know " + try.what + " yet\n"; status != 1 || problems != want {
			t.Errorf("got %d and %q, want %q", status, problems, want)
		}
	}
}

func TestBuildRefusesEachExampleItCannotRun(t *testing.T) {
	for _, name := range []string{"chat", "notes", "sharing", "site", "teams"} {
		_, problems, status := run(copied(t, name), "build", ".", "made.program")
		if status != 1 || !strings.Contains(problems, ": the engine doesn't know ") {
			t.Errorf("%s: got %d and %q", name, status, problems)
		}
	}
}

func TestBuildWritesNothingWhenSomethingIsWrong(t *testing.T) {
	folder := program(t, map[string]string{"todos.cos": swapped(t, "todos.cos", "addTodo(inside, title)", "addTodo(inside)")})
	_, checked, _ := run(folder, "check")
	if out, problems, status := run(folder, "build", ".", "made.program"); out != "" || problems != checked || status != 1 {
		t.Errorf("got %d, %q and %q", status, out, problems)
	}
	if _, err := os.Stat(filepath.Join(folder, "made.program")); !os.IsNotExist(err) {
		t.Error("something was written")
	}
}

func TestBuildSaysWhenItCannotWrite(t *testing.T) {
	if _, problems, status := run(example, "build", ".", filepath.Join(t.TempDir(), "none", "made.program")); status != 2 || problems == "" {
		t.Errorf("got %d and %q", status, problems)
	}
	for _, words := range [][]string{{"build"}, {"build", "."}, {"build", ".", "a", "b"}, {"build", ".", "--to"}} {
		if _, problems, status := run(example, words...); status != 2 || !strings.Contains(problems, "cosplay build <program> <file>") {
			t.Errorf("%q: got %d and %q", words, status, problems)
		}
	}
}

// A file the engine would turn away isn't written. docs/file.md names the limit.
func TestBuildKeepsToTheSizeOfAFile(t *testing.T) {
	const most = 262144
	spare := most - len(packed(t, example))
	for _, try := range []struct{ more, status int }{{spare, 0}, {spare + 1, 1}} {
		heading := "heading: \"To-dos" + strings.Repeat("!", try.more) + "\""
		folder := program(t, map[string]string{"todos.cos": swapped(t, "todos.cos", "heading: \"To-dos\"", heading)})
		_, problems, status := run(folder, "build", ".", "made.program")
		if status != try.status {
			t.Fatalf("%d more: got %d and %q", try.more, status, problems)
		}
		if _, err := os.Stat(filepath.Join(folder, "made.program")); os.IsNotExist(err) != (status == 1) {
			t.Errorf("%d more: ended with %d, and the file: %v", try.more, status, err)
		}
		if status == 1 && problems != "this program takes 262145 numbers, and a file for the engine has 262144 at most\n" {
			t.Errorf("got %q", problems)
		}
	}
}

// One wrong word behind build may not cost somebody their program. A file that build made before is written anew.
func TestBuildKeepsEveryFileItDidNotMake(t *testing.T) {
	folder := program(t, map[string]string{"notes.md": "Mine.", "other.program": "Mine too.", "draft.program": "cosplay notes\n", "zeros.program": "\x00\x00\x00\x00", "ones.program": "\x01\x00\x00\x00\x02\x00\x00\x00"})
	blank := filepath.Join(folder, "blank.program")
	if err := os.WriteFile(blank, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	before := contents(t, folder)
	for name := range before {
		out, problems, status := run(folder, "build", ".", name)
		want := name + " doesn't end in .program, so nothing was written\n"
		if strings.HasSuffix(name, ".program") {
			want = name + " is there already and is no built program, so nothing was written\n"
		}
		if out != "" || problems != want || status != 2 {
			t.Errorf("%s: got %d, %q and %q", name, status, out, problems)
		}
	}
	if _, _, status := run(folder, "build", ".", "new.txt"); status != 2 {
		t.Errorf("new.txt: got %d", status)
	}
	if after := contents(t, folder); !maps.Equal(before, after) {
		t.Errorf("the files changed: %v", after)
	}
	for range 2 {
		if _, problems, status := run(folder, "build", ".", "made.program"); status != 0 {
			t.Errorf("again: got %d and %q", status, problems)
		}
	}
}
