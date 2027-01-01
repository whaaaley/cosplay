package words_test

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/whaaaley/cosplay/src/program"
	"github.com/whaaaley/cosplay/src/reader"
	"github.com/whaaaley/cosplay/src/words"
)

// missing gives each word of the language that none of the programs uses as one. A field or a text that is called like a word doesn't count.
func missing(programs ...string) []string {
	var said []string
	for _, text := range programs {
		lines, _ := reader.Read(text)
		for _, word := range program.Read("example", lines).Words {
			said = append(said, word.Text)
		}
	}
	return slices.DeleteFunc(append(words.All(), words.Shared()...), func(word string) bool { return slices.Contains(said, word) })
}

func TestEachWordStandsInAnExample(t *testing.T) {
	files, err := filepath.Glob("../../docs/examples/*/*.cosplay")
	if err != nil || len(files) < 18 {
		t.Fatalf("%d files: %v", len(files), err)
	}
	var programs []string
	for _, file := range files {
		program, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		programs = append(programs, string(program))
	}
	if left := missing(programs...); len(left) > 0 {
		t.Errorf("no example shows %q", left)
	}
}

func TestAWordWithoutAnExampleIsNoticed(t *testing.T) {
	left := missing("// theme\nfrom notes take { card }\n\nscreen notes()\n  heading: \"go\"\n  main\n    button \"Go\" act card()\n\nform write()\n  field open \"open\"\n")
	for word, isMissing := range map[string]bool{"screen": false, "main": false, "take": false, "act": false, "field": false, "theme": true, "card": true, "go": true, "open": true} {
		if slices.Contains(left, word) != isMissing {
			t.Errorf("%s: missing should be %t in %q", word, isMissing, left)
		}
	}
}
