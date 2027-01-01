package words_test

import (
	"encoding/json"
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/whaaaley/cosplay/src/words"
)

// A list of words in the grammar, such as (if|on|then).
var listed = regexp.MustCompile(`\(([A-Za-z]+(?:\|[A-Za-z]+)*)\)`)

type rule struct {
	Include  string `json:"include"`
	Match    string `json:"match"`
	Patterns []rule `json:"patterns"`
}

type grammar struct {
	Patterns   []rule          `json:"patterns"`
	Repository map[string]rule `json:"repository"`
}

// reached gives each pattern an editor tries, from the top down. What nothing includes colors nothing.
func (g grammar) reached(rules []rule) []string {
	var found []string
	for _, one := range rules {
		if name, isIncluded := strings.CutPrefix(one.Include, "#"); isIncluded {
			one = g.Repository[name]
		}
		found = append(append(found, one.Match), g.reached(one.Patterns)...)
	}
	return found
}

func TestTheGrammarColorsEveryWord(t *testing.T) {
	text, err := os.ReadFile("../../grammars/cosplay.tmLanguage.json")
	if err != nil {
		t.Fatal(err)
	}
	var held grammar
	if err := json.Unmarshal(text, &held); err != nil {
		t.Fatal(err)
	}
	var colored []string
	for _, list := range listed.FindAllStringSubmatch(strings.Join(held.reached(held.Patterns), "\n"), -1) {
		colored = append(colored, strings.Split(list[1], "|")...)
	}
	all := append(words.All(), words.Shared()...)
	for _, word := range all {
		if !slices.Contains(colored, word) {
			t.Errorf("%s has no color", word)
		}
	}
	for _, word := range colored {
		if !slices.Contains(all, word) && word != "true" && word != "false" {
			t.Errorf("%s has a color and is no word of the language", word)
		}
	}
}
