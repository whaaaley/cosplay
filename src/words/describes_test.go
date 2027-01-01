package words_test

import (
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/whaaaley/cosplay/src/words"
)

var opening = regexp.MustCompile(`^\s*([a-z]\w*)(:?)`)

// miswritten gives each line of a program whose first word has a colon and shouldn't, or the other way round.
// Each line below theme is a setting, and always has its colon.
func miswritten(program string) []string {
	var wrong []string
	inTheme := false
	for _, line := range strings.Split(program, "\n") {
		found := opening.FindStringSubmatch(line)
		if found == nil {
			continue
		}
		if !strings.HasPrefix(line, " ") {
			inTheme = found[1] == "theme"
		}
		isSetting := inTheme && found[1] != "theme"
		if (isSetting || words.Describes(found[1])) != (found[2] == ":") {
			wrong = append(wrong, strings.TrimSpace(line))
		}
	}
	return wrong
}

func TestOnlyWordsThatDescribeHaveAColon(t *testing.T) {
	describing := []string{"at", "heading", "layout", "menu", "who", "empty", "sort", "search", "press"}
	for _, word := range append(words.All(), words.Shared()...) {
		if want := slices.Contains(describing, word); words.Describes(word) != want {
			t.Errorf("%s: the table says %v, and docs/language.md says %v", word, !want, want)
		}
	}
}

func TestExamplesPutColonsWhereTheyBelong(t *testing.T) {
	files, err := filepath.Glob("../../docs/examples/*/*.cosplay")
	if err != nil || len(files) == 0 {
		t.Fatalf("no examples: %v", err)
	}
	for _, file := range files {
		program, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		for _, line := range miswritten(string(program)) {
			t.Errorf("%s: %s", filepath.Base(file), line)
		}
	}
}

func TestAMisplacedColonIsNoticed(t *testing.T) {
	wrong := miswritten("screen notes()\n  at \"/\"\n  heading: \"Notes\"\n  main\n    paragraph: \"Hello\"\n    act: save()\n")
	if want := []string{`at "/"`, `paragraph: "Hello"`, "act: save()"}; !slices.Equal(wrong, want) {
		t.Errorf("found %q, and wrong are %q", wrong, want)
	}
}

func TestSettingsOfAThemeHaveAColon(t *testing.T) {
	wrong := miswritten("theme\n  accent: violet\n  corners round\n\nscreen notes()\n  at: \"/\"\n  accent: violet\n")
	if want := []string{"corners round", "accent: violet"}; !slices.Equal(wrong, want) {
		t.Errorf("found %q, and wrong are %q", wrong, want)
	}
}
