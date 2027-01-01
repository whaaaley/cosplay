package words_test

import (
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/whaaaley/cosplay/src/words"
)

func dictionary(t *testing.T) string {
	t.Helper()
	text, err := os.ReadFile("../../docs/dictionary.md")
	if err != nil {
		t.Fatal(err)
	}
	return string(text)
}

func TestDictionaryHoldsEveryWord(t *testing.T) {
	var written []string
	for _, row := range regexp.MustCompile("(?m)^\\| `(\\w+)` \\|").FindAllStringSubmatch(dictionary(t), -1) {
		written = append(written, row[1])
	}
	if held := append(words.All(), words.Shared()...); !slices.Equal(written, held) {
		t.Errorf("docs/dictionary.md lists %q, the table holds %q", written, held)
	}
}

func TestNoWordStandsTwice(t *testing.T) {
	seen := map[string]bool{}
	for _, word := range append(words.All(), words.Shared()...) {
		if seen[word] {
			t.Errorf("%s stands twice", word)
		}
		seen[word] = true
	}
}

func roleplay(t *testing.T) []string {
	t.Helper()
	text, err := os.ReadFile("testdata/roleplay.txt")
	if err != nil {
		t.Fatal(err)
	}
	return strings.Fields(string(text))
}

func TestNoWordTakesOneOfRoleplay(t *testing.T) {
	for _, word := range words.All() {
		if slices.Contains(roleplay(t), word) {
			t.Errorf("%s is a word of roleplay, so it is shared with its meaning or gets another name", word)
		}
	}
}

func TestSharedWordsAreRoleplays(t *testing.T) {
	for _, word := range words.Shared() {
		if !slices.Contains(roleplay(t), word) {
			t.Errorf("%s is called shared, but roleplay has no such word", word)
		}
	}
}
