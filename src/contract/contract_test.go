package contract_test

import (
	"os"
	"os/exec"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/whaaaley/cosplay/src/contract"
)

func text(least, most int64) contract.Type {
	return contract.Type{Kind: "text", Least: least, Most: most}
}

func id(table string) contract.Type { return contract.Type{Kind: "id", Table: table} }

func TestReadsTheToDoApp(t *testing.T) {
	file, err := os.ReadFile("../../docs/examples/todo/todos.json")
	if err != nil {
		t.Fatal(err)
	}
	got, mistakes := contract.Read("todos.json", file)
	if len(mistakes) > 0 {
		t.Fatalf("a right file has mistakes: %q", mistakes)
	}
	yes := contract.Type{Kind: "boolean"}
	todo := []contract.Field{{Name: "id", Type: id("Todo")}, {Name: "title", Type: text(1, 200)}, {Name: "finished", Type: yes}}
	written := []string{"NotFound", "Refused", "SignedOut", "AlreadyDone"}
	want := contract.Contract{Procedures: []contract.Procedure{
		{
			Name: "listTodos", Asks: "load", Input: []contract.Field{{Name: "inside", Type: id("TodoList")}},
			Rows: &contract.Rows{Of: "Todo", Limit: 100, Fields: todo}, Answers: []string{"SignedOut"}, Fails: "Failed to list the to-dos.",
		},
		{
			Name: "addTodo", Asks: "act", Input: []contract.Field{{Name: "inside", Type: id("TodoList")}, {Name: "title", Type: text(1, 200)}},
			Gives: todo, Answers: written[1:], Adds: []string{"Todo"}, Fails: "Failed to add the to-do.",
		},
		{
			Name: "finishTodo", Asks: "act", Input: []contract.Field{{Name: "id", Type: id("Todo")}, {Name: "finished", Type: yes}},
			Answers: written, Edits: []contract.Edit{{Table: "Todo", Fields: []string{"finished"}}}, Fails: "Failed to save the to-do.",
		},
		{
			Name: "deleteTodo", Asks: "act", Input: []contract.Field{{Name: "id", Type: id("Todo")}},
			Answers: written, Removes: []string{"Todo"}, Fails: "Failed to delete the to-do.",
		},
	}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got  %+v\nwant %+v", got, want)
	}
}

func TestReadsEveryType(t *testing.T) {
	user := id("User")
	for written, want := range map[string]contract.Type{
		`"time"`:                             {Kind: "time"},
		`"file"`:                             {Kind: "file"},
		`{"text": [0, 0]}`:                   text(0, 0),
		`{"number": [-5, 9007199254740991]}`: {Kind: "number", Least: -5, Most: 9007199254740991},
		`{"one": ["reader", "editor"]}`:      {Kind: "one", Values: []string{"reader", "editor"}},
		`{"list": {"id": "User"}, "least": 1, "most": 50}`: {Kind: "list", Item: &user, Least: 1, Most: 50},
		`{"optional": {"id": "User"}}`:                     {Kind: "optional", Item: &user},
		`{"fields": {"who": {"id": "User"}}}`:              {Kind: "fields", Fields: []contract.Field{{Name: "who", Type: user}}},
	} {
		got, mistakes := contract.Read("a.json", []byte(`{"version": 1, "procedures": {"see": {"asks": "load", "gives": {"it": `+written+`}, "fails": "No."}}}`))
		if len(mistakes) > 0 || len(got.Procedures) != 1 || len(got.Procedures[0].Gives) != 1 {
			t.Errorf("%s: got %+v and %q", written, got, mistakes)
			continue
		}
		if !reflect.DeepEqual(got.Procedures[0].Gives[0].Type, want) {
			t.Errorf("%s: got %+v", written, got.Procedures[0].Gives[0].Type)
		}
	}
}

// inside puts the lines of one procedure called see into a whole contract.
func inside(lines string) string { return `{"version": 1, "procedures": {"see": {` + lines + `}}}` }

// typed puts a type into an otherwise right procedure.
func typed(written string) string {
	return inside(`"asks": "act", "input": [{"name": "it", "type": ` + written + `}], "fails": "No."`)
}

func TestNamesEachMistake(t *testing.T) {
	const load, act, rows = `"asks": "load", "fails": "No."`, `"asks": "act", "fails": "No."`, `"rows": {"of": "Note", "limit": 9, "fields": {"id": {"id": "Note"}}}`
	for _, try := range []struct{ name, text, want string }{
		{"another version", `{"version": 2, "procedures": {}}`, `version: 1 is the only one there is`},
		{"no version", `{"procedures": {}}`, `version is missing`},
		{"no procedures", `{"version": 1}`, `procedures is missing`},
		{"an unknown key on top", `{"version": 1, "procedures": {}, "wobble": 1}`, `wobble: no such key`},
		{"not an object", `[]`, `needs an object`},
		{"a procedure twice", `{"version": 1, "procedures": {"see": {` + load + `}, "see": {` + load + `}}}`, `see: stands there twice`},
		{"an unknown key", inside(load + `, "wobble": 1`), `see.wobble: no such key`},
		{"a key twice", inside(load + `, "fails": "No."`), `see.fails: stands there twice`},
		{"no asks", inside(`"fails": "No."`), `see: asks is missing`},
		{"another asks", inside(`"asks": "delete", "fails": "No."`), `see.asks: "delete" isn't one of load, act and follow`},
		{"no fails", inside(`"asks": "load"`), `see: fails is missing`},
		{"an empty fails", inside(`"asks": "load", "fails": " "`), `see.fails: needs a text for people`},
		{"a parameter without a name", inside(load + `, "input": [{"type": "time"}]`), `see.input[0]: name is missing`},
		{"a parameter without a type", inside(load + `, "input": [{"name": "a"}]`), `see.input.a: type is missing`},
		{"a parameter twice", inside(load + `, "input": [{"name": "a", "type": "time"}, {"name": "a", "type": "time"}]`), `see.input.a: stands there twice`},
		{"gives and rows", inside(load + `, "gives": {"a": "time"}, ` + rows), `see: gives and rows never stand together`},
		{"a follow without rows", inside(`"asks": "follow", "fails": "No."`), `see: a follow needs rows`},
		{"rows of nothing", inside(load + `, "rows": {"limit": 9, "fields": {"a": "time"}}`), `see.rows: of is missing`},
		{"rows without fields", inside(load + `, "rows": {"of": "Note", "limit": 9}`), `see.rows: fields is missing`},
		{"rows without a limit", inside(load + `, "rows": {"of": "Note", "fields": {"a": "time"}}`), `see.rows: limit is missing`},
		{"a limit of 0", inside(load + `, "rows": {"of": "Note", "limit": 0, "fields": {"a": "time"}}`), `see.rows.limit: needs a whole number of at least 1`},
		{"a parameter called after", inside(load + `, "input": [{"name": "after", "type": "time"}], ` + rows), `see.input.after: whatever has rows takes this by itself`},
		{"a parameter called steps", inside(load + `, "input": [{"name": "steps", "type": "time"}], ` + rows), `see.input.steps: whatever has rows takes this by itself`},
		{"a load that adds", inside(load + `, "adds": ["Note"]`), `see.adds: a load writes nothing`},
		{"a load that removes", inside(load + `, "removes": ["Note"]`), `see.removes: a load writes nothing`},
		{"a follow that edits", inside(`"asks": "follow", "fails": "No.", "edits": {"Note": ["a"]}, ` + rows), `see.edits: a follow writes nothing`},
		{"a load that was done before", inside(load + `, "answers": ["AlreadyDone"]`), `see.answers: a load never gives AlreadyDone`},
		{"another answer", inside(act + `, "answers": ["Done"]`), `see.answers: "Done" isn't one of NotFound, Refused, SignedOut and AlreadyDone`},
		{"an answer twice", inside(act + `, "answers": ["Refused", "Refused"]`), `see.answers: "Refused" stands there twice`},
		{"no list of answers", inside(act + `, "answers": "Refused"`), `see.answers: needs a list`},
		{"a text without limits", typed(`{"text": []}`), `see.input.it: a text needs its shortest and longest length, as in { "text": [1, 200] }`},
		{"a text with half a limit", typed(`{"text": [1, 2.5]}`), `see.input.it: a text needs its shortest and longest length, as in { "text": [1, 200] }`},
		{"a number without limits", typed(`{"number": [1]}`), `see.input.it: a number needs its smallest and largest, as in { "number": [0, 100] }`},
		{"limits in the wrong order", typed(`{"text": [9, 1]}`), `see.input.it: the first limit is larger than the second`},
		{"a length below 0", typed(`{"text": [-1, 1]}`), `see.input.it: a length is never below 0`},
		{"a number too large", typed(`{"number": [0, 9007199254740992]}`), `see.input.it: a limit lies within 9007199254740991 above or below zero`},
		{"a number far too large", typed(`{"number": [0, 99999999999999999999]}`), `see.input.it: a limit lies within 9007199254740991 above or below zero`},
		{"an unknown type", typed(`"string"`), `see.input.it: "string" is no type`},
		{"an unknown kind", typed(`{"uuid": "Note"}`), `see.input.it: "uuid" is no type`},
		{"two kinds", typed(`{"id": "Note", "text": [1, 2]}`), `see.input.it: id and text can't stand in one type`},
		{"limits at a type that has none", typed(`{"id": "Note", "most": 2}`), `see.input.it: most belongs to a list`},
		{"no kind", typed(`{}`), `see.input.it: needs a type`},
		{"a list without most", typed(`{"list": "time", "least": 1}`), `see.input.it: a list needs least and most`},
		{"a mistake in a list", typed(`{"list": "string", "least": 1, "most": 2}`), `see.input.it.list: "string" is no type`},
		{"a mistake in an opened row", typed(`{"fields": {"a": "string"}}`), `see.input.it.a: "string" is no type`},
		{"one of nothing", typed(`{"one": []}`), `see.input.it: one needs at least one value`},
		{"a value twice", typed(`{"one": ["a", "a"]}`), `see.input.it: "a" stands there twice`},
		{"an id of nothing", typed(`{"id": ""}`), `see.input.it: id needs the name of a table`},
		{"a kind twice", typed(`{"text": [1, 200], "text": [1, 20]}`), `see.input.it.text: stands there twice`},
		{"a field twice", inside(load + `, "gives": {"a": "time", "a": "file"}`), `see.gives.a: stands there twice`},
		{"a key of rows twice", inside(load + `, "rows": {"of": "Note", "limit": 9, "limit": 8, "fields": {"a": "time"}}`), `see.rows.limit: stands there twice`},
		{"a table edited twice", inside(act + `, "edits": {"Note": ["a"], "Note": ["b"]}`), `see.edits.Note: stands there twice`},
		{"a parameter's key twice", inside(load + `, "input": [{"name": "a", "name": "b", "type": "time"}]`), `see.input[0].name: stands there twice`},
		{"input without an order", inside(act + `, "input": {"id": {"id": "Note"}}`), `see.input: needs a list`},
		{"gives as a list", inside(load + `, "gives": ["a"]`), `see.gives: needs an object`},
		{"a secret that is given", inside(load + `, "gives": {"a": {"secret": "Invite"}}`), `see.gives.a: a secret stands in input alone`},
		{"a secret in a row", inside(load + `, "rows": {"of": "Note", "limit": 9, "fields": {"a": {"optional": {"secret": "Invite"}}}}`), `see.rows.fields.a: a secret stands in input alone`},
		{"a secret of nothing", typed(`{"secret": ""}`), `see.input.it: secret needs the name of a table`},
		{"a number too small", typed(`{"number": [-9007199254740992, 0]}`), `see.input.it: a limit lies within 9007199254740991 above or below zero`},
	} {
		t.Run(try.name, func(t *testing.T) {
			_, mistakes := contract.Read("a.json", []byte(try.text))
			if want := []string{"a.json: " + try.want}; !slices.Equal(mistakes, want) {
				t.Errorf("got  %q\nwant %q", mistakes, want)
			}
		})
	}
}

func TestNamesAllMistakesInTheOrderOfTheFile(t *testing.T) {
	_, mistakes := contract.Read("a.json", []byte(`{"version": 3, "procedures": {
		"zoo": {"asks": "delete", "fails": ""},
		"ant": {"asks": "load", "adds": ["Ant"], "fails": "No."}
	}}`))
	want := []string{
		`a.json: version: 1 is the only one there is`,
		`a.json: zoo.asks: "delete" isn't one of load, act and follow`,
		`a.json: zoo.fails: needs a text for people`,
		`a.json: ant.adds: a load writes nothing`,
	}
	if !slices.Equal(mistakes, want) {
		t.Errorf("got  %q\nwant %q", mistakes, want)
	}
}

func TestOrderGoesByTheFileAndNotByTheKey(t *testing.T) {
	_, mistakes := contract.Read("a.json", []byte(inside(`"fails": "", "answers": ["Done"], "asks": "delete"`)))
	want := []string{
		`a.json: see.fails: needs a text for people`,
		`a.json: see.answers: "Done" isn't one of NotFound, Refused, SignedOut and AlreadyDone`,
		`a.json: see.asks: "delete" isn't one of load, act and follow`,
	}
	if !slices.Equal(mistakes, want) {
		t.Errorf("got  %q\nwant %q", mistakes, want)
	}
}

func TestReadsASecretInInput(t *testing.T) {
	got, mistakes := contract.Read("a.json", []byte(typed(`{"secret": "Invite"}`)))
	if want := (contract.Type{Kind: "secret", Table: "Invite"}); len(mistakes) > 0 || !reflect.DeepEqual(got.Procedures[0].Input[0].Type, want) {
		t.Errorf("got %+v and %q", got, mistakes)
	}
}

func TestReadsAStream(t *testing.T) {
	got, mistakes := contract.Read("a.json", []byte(inside(
		`"asks": "follow", "answers": ["NotFound"], "rows": {"of": "Message", "limit": 50, "fields": {"sent": "time"}}, "fails": "No."`)))
	want := []contract.Procedure{{
		Name: "see", Asks: "follow", Answers: []string{"NotFound"}, Fails: "No.",
		Rows: &contract.Rows{Of: "Message", Limit: 50, Fields: []contract.Field{{Name: "sent", Type: contract.Type{Kind: "time"}}}},
	}}
	if len(mistakes) > 0 || !reflect.DeepEqual(got.Procedures, want) {
		t.Errorf("got %+v and %q", got.Procedures, mistakes)
	}
}

func TestSaysWhereTheJSONBreaks(t *testing.T) {
	for text, place := range map[string]string{
		"{\n  \"version\": 1,\n  oops\n}": "a.json:3:3: ",
		"{\"version\": 1":                 "a.json:1:14: ",
		"":                                "a.json:1:1: ",
		"{} {}":                           "a.json:1:4: ",
	} {
		_, mistakes := contract.Read("a.json", []byte(text))
		if len(mistakes) != 1 || !strings.HasPrefix(mistakes[0], place+"this isn't JSON") {
			t.Errorf("%q: got %q, and it breaks at %s", text, mistakes, place)
		}
	}
}

func TestPlacesALimitTooLargeForAnyNumber(t *testing.T) {
	for _, limit := range []string{"1e400", "-1e400", "1e99999999999999999999"} {
		_, mistakes := contract.Read("a.json", []byte(inside(`"asks": "load", "gives": {"count": {"number": [`+limit+`, 9]}}, "fails": "No."`)))
		if want := []string{`a.json: see.gives.count: a limit lies within 9007199254740991 above or below zero`}; !slices.Equal(mistakes, want) {
			t.Errorf("%s: got %q, want %q", limit, mistakes, want)
		}
	}
}

func TestOrderHoldsInsideEveryPart(t *testing.T) {
	for _, try := range []struct{ name, text, first, second string }{
		{"a key twice after a mistake", inside(`"asks": "delete", "fails": "No.", "fails": "No."`), `see.asks: "delete"`, `see.fails: stands there twice`},
		{"an answer twice after a wrong one", inside(`"asks": "act", "fails": "No.", "answers": ["Done", "Refused", "Refused"]`), `see.answers: "Done"`, `see.answers: "Refused"`},
		{"limits after the item of a list", typed(`{"list": "string", "least": 2, "most": 1}`), `see.input.it.list: "string"`, `see.input.it: the first limit`},
		{"limits before the item of a list", typed(`{"least": 2, "most": 1, "list": "string"}`), `see.input.it: the first limit`, `see.input.it.list: "string"`},
	} {
		t.Run(try.name, func(t *testing.T) {
			_, mistakes := contract.Read("a.json", []byte(try.text))
			if len(mistakes) != 2 || !strings.HasPrefix(mistakes[0], "a.json: "+try.first) || !strings.HasPrefix(mistakes[1], "a.json: "+try.second) {
				t.Errorf("got %q, want %s and then %s", mistakes, try.first, try.second)
			}
		})
	}
}

func TestReadsAWholeNumberHoweverItIsWritten(t *testing.T) {
	for written, want := range map[string]contract.Type{
		`[0.0, 1e2]`:                      {Kind: "number", Least: 0, Most: 100},
		`[-2.50E+1, 1000e-1]`:             {Kind: "number", Least: -25, Most: 100},
		`[0e999, 9.007199254740991e15]`:   {Kind: "number", Least: 0, Most: 9007199254740991},
		`[-0, 0.00000000000000000001e20]`: {Kind: "number", Least: 0, Most: 1},
	} {
		got, mistakes := contract.Read("a.json", []byte(typed(`{"number": `+written+`}`)))
		if len(mistakes) > 0 || !reflect.DeepEqual(got.Procedures[0].Input[0].Type, want) {
			t.Errorf("%s: got %+v and %q", written, got, mistakes)
		}
	}
	got, mistakes := contract.Read("a.json", []byte(`{"version": 1.0, "procedures": {"see": {"asks": "load", "rows": {"of": "Note", "limit": 1e2, "fields": {"at": "time"}}, "fails": "No."}}}`))
	if len(mistakes) > 0 || got.Procedures[0].Rows.Limit != 100 {
		t.Errorf("a limit of 1e2: got %+v and %q", got, mistakes)
	}
	for _, part := range []string{"1.00000000000000000001", "1e-400"} {
		if _, mistakes := contract.Read("a.json", []byte(typed(`{"number": [0, `+part+`]}`))); len(mistakes) != 1 || !strings.Contains(mistakes[0], "a number needs") {
			t.Errorf("%s isn't whole: got %q", part, mistakes)
		}
	}
}

func TestBuildsForA32BitComputer(t *testing.T) {
	build := exec.Command("go", "build", ".")
	build.Env = append(os.Environ(), "GOOS=linux", "GOARCH=arm", "CGO_ENABLED=0")
	if said, err := build.CombinedOutput(); err != nil {
		t.Errorf("%v: %s", err, said)
	}
}
