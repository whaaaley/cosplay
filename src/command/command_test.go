package command_test

import (
	"bytes"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/whaaaley/cosplay/src/command"
)

const example = "../../docs/examples/todo"

// run gives what the command says and its exit status, run in folder.
func run(folder string, words ...string) (out, problems string, status int) {
	var said, wrong bytes.Buffer
	status = command.Run(folder, words, &said, &wrong)
	return said.String(), wrong.String(), status
}

// program copies the to-do app into a new folder, with these files put in its place or beside it. An empty one is left out.
func program(t *testing.T, changed map[string]string) string {
	t.Helper()
	folder := t.TempDir()
	files := contents(t, example)
	maps.Copy(files, changed)
	for name, text := range files {
		if text == "" {
			continue
		}
		if err := os.WriteFile(filepath.Join(folder, name), []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return folder
}

// contents gives each file below a folder by its name.
func contents(t *testing.T, folder string) map[string]string {
	t.Helper()
	files := map[string]string{}
	err := filepath.WalkDir(folder, func(path string, one fs.DirEntry, err error) error {
		if err != nil || one.IsDir() {
			return err
		}
		text, err := os.ReadFile(path)
		name, _ := filepath.Rel(folder, path)
		files[filepath.ToSlash(name)] = string(text)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return files
}

// swapped gives a file of the to-do app with one piece of it changed.
func swapped(t *testing.T, file, old, with string) string {
	t.Helper()
	text := contents(t, example)[file]
	if strings.Count(text, old) != 1 {
		t.Fatalf("%q doesn't stand in %s exactly once", old, file)
	}
	return strings.Replace(text, old, with, 1)
}

func TestTheToDoAppIsRight(t *testing.T) {
	if out, problems, status := run(example, "check"); out != "2 files, no problems\n" || problems != "" || status != 0 {
		t.Errorf("got %q, %q and %d", out, problems, status)
	}
}

func TestNamesEachMistakeWithItsPlace(t *testing.T) {
	for _, try := range []struct{ name, old, with, want string }{
		{"a tab", `  heading: "To-dos"`, "\theading: \"To-dos\"", `7:1: a tab can't stand here, so use two spaces for each level`},
		{"one space", `  heading: "To-dos"`, ` heading: "To-dos"`, `7:2: a level is two spaces, and here are 1`},
		{"two levels at once", `  heading: "To-dos"`, `      heading: "To-dos"`, `7:7: nothing above this takes a block here`},
		{"an open text", `"To-dos"`, `"To-dos`, `7:12: this text has no end`},
		{"a strange sign", `"To-dos"`, `"To-dos" %`, `7:21: % has no meaning here`},
		{"an unknown word", `heading: "To-dos"`, `title: "To-dos"`, `7:3: title is no word of the language`},
		{"a word in the wrong place", `  column title "To-do"`, `  section "To-do"`, `16:7: section can't stand in items`},
		{"no colon", `heading: "To-dos"`, `heading "To-dos"`, `7:3: heading describes, so it needs a colon`},
		{"a colon too many", `column title "To-do"`, `column: title "To-do"`, `16:7: column takes no colon`},
		{"something twice", "  heading: \"To-dos\"\n", "  heading: \"To-dos\"\n  heading: \"To-dos\"\n", `8:3: heading stands there twice`},
		{"something behind the end", `heading: "To-dos"`, `heading: "To-dos" main`, `7:21: nothing more can stand on this line`},
		{"no such procedure", `listTodos, addTodo,`, `listTodos, addTodo, wobble,`, `3:39: wobble isn't in todos.json`},
		{"a name that isn't taken", `listTodos, addTodo,`, `listTodos,`, `22:20: addTodo isn't taken from todos`},
		{"a load of what writes", `load listTodos(inside)`, `load addTodo(inside, "a")`, `9:22: addTodo writes, so it is asked with act`},
		{"an act of what only reads", `act addTodo(inside, title)`, `act listTodos(inside)`, `22:20: listTodos only reads, so it is asked with load`},
		{"a removal without a question", `open dropTodo(todo)`, `act deleteTodo(todo.id)`, `17:27: deleteTodo removes a row, so it has to be asked from a confirm`},
		{"an input that is missing", `addTodo(inside, title)`, `addTodo(inside)`, `22:20: addTodo also needs title: text(1 to 200)`},
		{"an input too many", `deleteTodo(todo.id)`, `deleteTodo(todo.id, todo.title)`, `26:43: deleteTodo takes 1 value, and this is one more`},
		{"another kind of input", `deleteTodo(todo.id)`, `deleteTodo(todo.title)`, `26:34: deleteTodo needs Todo.id for id, and this is text(1 to 200)`},
		{"the id of another table", `finishTodo(todo.id, finished)`, `finishTodo(inside, finished)`, `15:45: finishTodo needs Todo.id for id, and this is TodoList.id`},
		{"an unknown name", `deleteTodo(todo.id)`, `deleteTodo(wobble.id)`, `26:34: nothing here is called wobble`},
		{"an unknown field", `deleteTodo(todo.id)`, `deleteTodo(todo.wobble)`, `26:39: todo has no field wobble`},
		{"a column of nothing", `column title`, `column wobble`, `16:14: a row of listTodos has no field wobble`},
		{"a switch of a text", `switch finished "Done" act finishTodo(todo.id, finished)`, `switch title "Done" act finishTodo(todo.id, title)`, `15:14: a switch needs a boolean, and title is text(1 to 200)`},
		{"a form that isn't there", `open writeTodo(inside)`, `open wobble(inside)`, `12:29: there is no form or confirm called wobble`},
		{"a form without its input", `open writeTodo(inside)`, `open writeTodo()`, `12:29: writeTodo also needs inside: TodoList.id`},
		{"a field no procedure asks for", `field title "To-do"`, `field wobble "To-do"`, `21:9: addTodo asks for nothing called wobble`},
		{"rows of nothing", `items todo of todos`, `items todo of wobble`, `13:19: nothing here is called wobble`},
		{"rows of one value", `items todo of todos`, `items todo of inside`, `13:19: inside has no rows`},
		{"no address", "  at: \"/lists/{inside}\"\n", "", `5:1: todos needs at: and its address`},
		{"no heading", "  heading: \"To-dos\"\n", "", `5:1: todos needs heading: and a title`},
		{"an address without a parameter", `"/lists/{inside}"`, `"/lists"`, `6:7: the address lacks {inside}`},
		{"an address with another parameter", `"/lists/{inside}"`, `"/lists/{inside}/{wobble}"`, `6:7: todos has no parameter wobble`},
		{"an address that isn't one", `"/lists/{inside}"`, `"lists/{inside}"`, `6:7: an address begins with /`},
		{"a parameter of an unknown type", `screen todos(inside: TodoList.id)`, `screen todos(inside: wobble)`, `5:22: wobble is no type`},
		{"an unknown table", `form writeTodo(inside: TodoList.id)`, `form writeTodo(inside: Wobble.id)`, `19:24: no procedure here knows a table Wobble`},
		{"a screen called like a procedure", `screen todos(`, `screen listTodos(`, `5:8: listTodos is a procedure of todos already`},
		{"two with one name", "act deleteTodo(todo.id)", "act deleteTodo(todo.id)\n\nform writeTodo(inside: TodoList.id)\n  heading: \"Again\"\n  field title \"To-do\"\n  button \"Add\" act addTodo(inside, title)", `28:6: writeTodo is called so already in line 19`},
		{"a form that asks nothing", "  button \"Add\" act addTodo(inside, title)\n", "", `19:1: writeTodo needs one button with act`},
		{"an unknown domain", `from todos take`, `from wobble take`, `3:6: there is no wobble.json in this folder`},
		{"use in a screen's file", "screen todos(", "use vue for framework\n\nscreen todos(", `5:1: use stands in app.cosplay alone`},
	} {
		t.Run(try.name, func(t *testing.T) {
			folder := program(t, map[string]string{"todos.cosplay": swapped(t, "todos.cosplay", try.old, try.with)})
			out, problems, status := run(folder, "check")
			first, _, _ := strings.Cut(problems, "\n")
			if want := "todos.cosplay:" + try.want; out != "" || first != want || status != 1 {
				t.Errorf("got %q and %d from\n%s\nwant %s", out, status, problems, want)
			}
		})
	}
}

func TestOneMistakeIsNamedOnce(t *testing.T) {
	folder := program(t, map[string]string{"todos.cosplay": swapped(t, "todos.cosplay", `deleteTodo(todo.id)`, `deleteTodo(todo.title)`)})
	want := "todos.cosplay:26:34: deleteTodo needs Todo.id for id, and this is text(1 to 200)\n1 problem in 1 file\n"
	if _, problems, _ := run(folder, "check"); problems != want {
		t.Errorf("got %q", problems)
	}
}

func TestNamesEveryMistakeAtOnce(t *testing.T) {
	text := strings.Replace(swapped(t, "todos.cosplay", `column title`, `column wobble`), `addTodo(inside, title)`, `addTodo(inside)`, 1)
	app := swapped(t, "app.cosplay", "use vue for framework\n", "")
	_, problems, status := run(program(t, map[string]string{"todos.cosplay": text, "app.cosplay": app}), "check")
	lines := strings.Split(problems, "\n")
	for _, want := range []string{
		"app.cosplay:1:1: framework has no tool. It gets one with use <tool> for framework",
		"todos.cosplay:16:14: a row of listTodos has no field wobble",
		"todos.cosplay:22:20: addTodo also needs title: text(1 to 200)",
		"3 problems in 2 files",
	} {
		if !slices.Contains(lines, want) {
			t.Errorf("%s is missing in\n%s", want, problems)
		}
	}
	if len(lines) != 5 || !slices.IsSorted(lines[:3]) || status != 1 {
		t.Errorf("the order or the number is wrong, with %d:\n%s", status, problems)
	}
}

func TestToolsAreNamedInTheAppFile(t *testing.T) {
	for _, try := range []struct{ name, old, with, want string }{
		{"an unknown job", `for framework`, `for wobble`, `wobble is no job`},
		{"a job twice", "use vue for framework\n", "use vue for framework\nuse vue for framework\n", `framework has a tool already`},
	} {
		t.Run(try.name, func(t *testing.T) {
			_, problems, status := run(program(t, map[string]string{"app.cosplay": swapped(t, "app.cosplay", try.old, try.with)}), "check")
			if !strings.Contains(problems, ": "+try.want+"\n") || status != 1 {
				t.Errorf("got %d and %s", status, problems)
			}
		})
	}
	// Which tools there are is for the glue to know, so a new one needs no change here.
	folder := program(t, map[string]string{"app.cosplay": swapped(t, "app.cosplay", "use vue for", "use wobble for")})
	if _, problems, status := run(folder, "check"); status != 0 {
		t.Errorf("a tool of any name: got %d and %s", status, problems)
	}
	_, problems, status := run(program(t, map[string]string{"app.cosplay": ""}), "check")
	if !strings.HasPrefix(problems, "app.cosplay:1:1: framework has no tool. It gets one with use <tool> for framework\n") || status != 1 {
		t.Errorf("without app.cosplay: got %d and %s", status, problems)
	}
}

func TestAWrongContractIsNamedAndNothingElse(t *testing.T) {
	folder := program(t, map[string]string{"todos.json": `{"version": 2, "procedures": {}}`})
	want := "todos.json: version: 1 is the only one there is\n1 problem in 1 file\n"
	if _, problems, status := run(folder, "check"); problems != want || status != 1 {
		t.Errorf("got %d and %q", status, problems)
	}
}

func TestAFileActsOnlyWithItsOwnDomain(t *testing.T) {
	other := "from todos take { addTodo }\n\nform quick(inside: TodoList.id)\n  heading: \"Quick\"\n  field title \"To-do\"\n  button \"Add\" act addTodo(inside, title)\n"
	_, problems, status := run(program(t, map[string]string{"notes.cosplay": other}), "check")
	if want := "notes.cosplay:6:20: addTodo belongs to todos, so only todos.cosplay can ask it with act\n1 problem in 1 file\n"; problems != want || status != 1 {
		t.Errorf("got %d and %q", status, problems)
	}
}

func TestAWrongCommandSaysHowItIsUsed(t *testing.T) {
	for _, words := range [][]string{{}, {"wobble"}, {"write"}, {"check", "--to", "a"}} {
		if _, problems, status := run(example, words...); status != 2 || !strings.Contains(problems, "cosplay check [files, folders]") {
			t.Errorf("%q: got %d and %q", words, status, problems)
		}
	}
	if _, problems, status := run(t.TempDir(), "check"); status != 2 || problems != "there is no program in .\n" {
		t.Errorf("an empty folder: got %d and %q", status, problems)
	}
	if _, problems, status := run(example, "check", "wobble"); status != 2 || problems != "there is no program in wobble\n" {
		t.Errorf("a missing folder: got %d and %q", status, problems)
	}
}

func TestTakesAFolderOrAFile(t *testing.T) {
	for _, name := range []string{"todo", "todo/todos.cosplay"} {
		if out, problems, status := run("../../docs/examples", "check", name); out != "2 files, no problems\n" || status != 0 {
			t.Errorf("%s: got %q, %q and %d", name, out, problems, status)
		}
	}
}

func TestTwoDomainsKeepTheirOwnProcedures(t *testing.T) {
	work := "from work take { listTodos }\n\nscreen chores()\n  at: \"/work\"\n  heading: \"Work\"\n\n  const jobs = load listTodos()\n\n  main\n    items job of jobs\n      column name \"Job\"\n"
	offers := `{"version": 1, "procedures": {"listTodos": {"asks": "load", "fails": "No.", "rows": {"of": "Job", "limit": 9, "fields": {"id": {"id": "Job"}, "name": {"text": [1, 50]}}}}}}`
	folder := program(t, map[string]string{"work.cosplay": work, "work.json": offers})
	if out, problems, status := run(folder, "check"); out != "3 files, no problems\n" || status != 0 {
		t.Errorf("got %d, %q and %s", status, out, problems)
	}
}

func TestAScreenOrFormCanHaveAnyName(t *testing.T) {
	for _, name := range []string{"page", "button", "list", "switch1", "saying", "props", "opened", "questionDialog", "formDialog", "field1", "todosScreen", "string", "promise", "visit", "component", "params"} {
		text := contents(t, example)["todos.cosplay"]
		for old, with := range map[string]string{"screen todos(": "screen " + name + "(", "writeTodo(": name + "Too(", "dropTodo(": name + "Three("} {
			text = strings.ReplaceAll(text, old, with)
		}
		if _, problems, status := run(program(t, map[string]string{"todos.cosplay": text}), "check"); status != 0 {
			t.Errorf("a screen called %s: got %d and %s", name, status, problems)
		}
	}
}

func TestARowThatIsAskedAboutNeedsItsOwnId(t *testing.T) {
	work := "from work take { listJobs, doJob }\n\nscreen chores()\n  at: \"/work\"\n  heading: \"Work\"\n\n  const jobs = load listJobs()\n\n  main\n    items job of jobs\n      column name \"Job\"\n      button \"Do\" act doJob(job.name)\n"
	offers := `{"version": 1, "procedures": {"listJobs": {"asks": "load", "fails": "No.", "rows": {"of": "Job", "limit": 9, "fields": {KEY"name": {"text": [1, 50]}}}}, "doJob": {"asks": "act", "fails": "No.", "input": [{"name": "name", "type": {"text": [1, 50]}}]}}}`
	_, problems, status := run(program(t, map[string]string{"work.cosplay": work, "work.json": strings.Replace(offers, "KEY", "", 1)}), "check")
	if want := "work.cosplay:12:23: a row of listJobs has no id of its own, so what came of doJob couldn't be told apart\n"; !strings.HasPrefix(problems, want) || status != 1 {
		t.Errorf("without an id: got %d and %q", status, problems)
	}
	withId := map[string]string{"work.cosplay": work, "work.json": strings.Replace(offers, "KEY", `"number": {"id": "Job"}, `, 1)}
	if _, problems, status := run(program(t, withId), "check"); status != 0 {
		t.Errorf("with an id: got %d and %s", status, problems)
	}
}
