package files

import (
	"maps"
	"path/filepath"
	"slices"
	"strings"

	"github.com/whaaaley/cosplay/src/checker"
)

// beside is the folder of a program, where the articles and pictures it names lie.
type beside string

func (b beside) HasFile(path string) bool {
	return isFile(filepath.Join(string(b), filepath.FromSlash(path)))
}

func (b beside) Articles(folder string) []checker.Article {
	texts := markdownIn(filepath.Join(string(b), filepath.FromSlash(folder)))
	var found []checker.Article
	for _, name := range slices.Sorted(maps.Keys(texts)) {
		found = append(found, checker.Article{Name: strings.TrimSuffix(name, ".md"), Fields: onTop(texts[name])})
	}
	return found
}

// onTop reads the lines such as title: First steps that stand between two lines of --- at the top of an article.
func onTop(text string) map[string]string {
	fields := map[string]string{}
	lines := strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n")
	end := slices.Index(lines[1:], "---")
	if lines[0] != "---" || end < 0 {
		return fields
	}
	for _, line := range lines[1 : end+1] {
		name, value, hasColon := strings.Cut(line, ":")
		if value = strings.Trim(strings.TrimSpace(value), `"'`); hasColon && value != "" {
			fields[strings.TrimSpace(name)] = value
		}
	}
	return fields
}
