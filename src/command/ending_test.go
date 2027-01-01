package command_test

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// before is the ending programs had at first. It is put together here, so that this file holds no mention of it.
const before = "." + "cosplay"

const noScreen = "app.cos:1:1: this program has no screen, so there is nothing to show"

func TestAProgramWithoutAScreenIsRefused(t *testing.T) {
	tools := contents(t, example)["app.cos"]
	for _, try := range []struct {
		name  string
		files map[string]string
	}{
		{"the file with the screen is missing", map[string]string{"app.cos": tools, "todos.cos": ""}},
		{"the file with the screen kept the ending of before", map[string]string{"app.cos": tools, "todos.cos": "", "todos" + before: contents(t, example)["todos.cos"]}},
		{"the file is there and shows nothing", map[string]string{"app.cos": tools, "todos.cos": "from todos take { listTodos }\n"}},
	} {
		t.Run(try.name, func(t *testing.T) {
			folder := program(t, try.files)
			out, checked, status := run(folder, "check")
			if out != "" || status != 1 || !slices.Contains(strings.Split(checked, "\n"), noScreen) {
				t.Errorf("check: got %d, %q and %q", status, out, checked)
			}
			out, built, status := run(folder, "build", ".", "made.program")
			if out != "" || status != 1 || built != checked {
				t.Errorf("build: got %d, %q and %q", status, out, built)
			}
			if _, err := os.Stat(filepath.Join(folder, "made.program")); !os.IsNotExist(err) {
				t.Error("something was written")
			}
		})
	}
}

// The mistake stands in a file that is there, or an editor leads nowhere.
func TestAMissingScreenIsNamedInAFileThatIsThere(t *testing.T) {
	folder := program(t, map[string]string{"app.cos": "", "todos.cos": "// Nothing yet.\n"})
	_, problems, status := run(folder, "check")
	lines := strings.Split(problems, "\n")
	if want := strings.Replace(noScreen, "app.cos", "todos.cos", 1); status != 1 || !slices.Contains(lines, want) || slices.Contains(lines, noScreen) {
		t.Errorf("got %d and %q", status, problems)
	}
}

// A screen that can't be read is a mistake of its own, and it is there all the same.
func TestAScreenThatCannotBeReadIsNotMissing(t *testing.T) {
	folder := program(t, map[string]string{"todos.cos": swapped(t, "todos.cos", "screen todos(", "scren todos(")})
	_, problems, status := run(folder, "check")
	lines := strings.Split(problems, "\n")
	if status != 1 || !slices.Contains(lines, "todos.cos:5:1: scren is no word of the language") || slices.Contains(lines, noScreen) {
		t.Errorf("got %d and %q", status, problems)
	}
}

func TestTheEndingOfBeforeIsNoProgram(t *testing.T) {
	folder := t.TempDir()
	for name, text := range contents(t, example) {
		name = strings.Replace(name, ".cos", before, 1)
		if err := os.WriteFile(filepath.Join(folder, name), []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	for _, words := range [][]string{{"check"}, {"check", "todos" + before}, {"build", ".", "made.program"}} {
		out, problems, status := run(folder, words...)
		if out != "" || status != 2 || !strings.HasPrefix(problems, "there is no program in ") {
			t.Errorf("%q: got %d, %q and %q", words, status, out, problems)
		}
	}
	if _, err := os.Stat(filepath.Join(folder, "made.program")); !os.IsNotExist(err) {
		t.Error("something was written")
	}
}

// No file of the repository may still teach the ending of before. The names of colors in the grammar end that way for good.
func TestNothingHasTheEndingOfBefore(t *testing.T) {
	const root = "../.."
	if _, err := os.Stat(filepath.Join(root, ".git")); os.IsNotExist(err) {
		t.Skip("a copy without git can't tell its own files from others")
	}
	listed, err := exec.Command("git", "-C", root, "ls-files", "-z").Output()
	if err != nil {
		t.Fatal(err)
	}
	mention := regexp.MustCompile(regexp.QuoteMeta(before) + `\b`)
	names := strings.Split(strings.TrimSuffix(string(listed), "\x00"), "\x00")
	if len(names) < 50 {
		t.Fatalf("git knows only %d files", len(names))
	}
	for _, name := range names {
		if strings.HasSuffix(name, before) {
			t.Errorf("%s has the ending of before", name)
		}
		about, err := os.Lstat(filepath.Join(root, name))
		if err != nil || !about.Mode().IsRegular() || strings.HasPrefix(name, "grammars/") {
			continue
		}
		text, err := os.ReadFile(filepath.Join(root, name))
		if err != nil {
			t.Fatal(err)
		}
		if at := mention.FindIndex(text); at != nil {
			t.Errorf("%s:%d speaks of the ending of before", name, 1+strings.Count(string(text[:at[0]]), "\n"))
		}
	}
}

func TestEditorsKnowTheEnding(t *testing.T) {
	text, err := os.ReadFile("../../grammars/cosplay.tmLanguage.json")
	if err != nil {
		t.Fatal(err)
	}
	var grammar struct{ FileTypes []string }
	if err := json.Unmarshal(text, &grammar); err != nil || !slices.Equal(grammar.FileTypes, []string{"cos"}) {
		t.Errorf("got %q and %v", grammar.FileTypes, err)
	}
}
