// Package words holds every word of the language.
package words

import "slices"

// All gives the words in the order of docs/dictionary.md.
func All() []string {
	return []string{
		"app", "screen", "at", "layout", "menu", "main", "aside", "heading",
		"load", "act", "items", "column", "sort", "search", "empty", "press",
		"button", "switch", "form", "field", "confirm", "paragraph", "then", "open",
		"go", "as", "part", "ready", "theme",
		"follow", "on", "among", "section", "card", "picture", "article", "articles",
	}
}

// Shared gives the words that mean the same in roleplay.
func Shared() []string {
	return []string{"from", "take", "use", "for", "const", "of", "newest", "who", "anyone", "NotFound", "if", "Nothing"}
}

// Describes tells whether a word stands at the start of its line with a colon.
func Describes(word string) bool {
	return slices.Contains([]string{
		"at", "heading", "layout", "menu", "who", "empty", "sort", "search", "press",
	}, word)
}
