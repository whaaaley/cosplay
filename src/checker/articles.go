package checker

import (
	"fmt"
	"maps"
	"path"
	"slices"
	"strings"
	"time"

	"github.com/whaaaley/cosplay/src/contract"
	"github.com/whaaaley/cosplay/src/program"
)

// articles gives the Markdown files of a folder as rows. A field counts when every file has it.
func (c *checker) articles(load *program.Load) *program.Procedure {
	folder := load.Articles.Text
	if !c.isInside(load.Articles) {
		return nil
	}
	files := c.beside.Articles(folder)
	if len(files) == 0 {
		c.wrong(load.Articles.Place, "%s has no Markdown files", folder)
		return nil
	}
	lacks := func(field string) string {
		for _, one := range files {
			if _, ok := one.Fields[field]; !ok {
				return fmt.Sprintf("%s.md in %s", one.Name, folder)
			}
		}
		return ""
	}
	fields := []contract.Field{{Name: "name", Type: contract.Type{Kind: "article"}}}
	for _, name := range slices.Sorted(maps.Keys(files[0].Fields)) {
		if name == "name" || lacks(name) != "" {
			continue
		}
		kind := "text"
		if !slices.ContainsFunc(files, func(one Article) bool { return !isDay(one.Fields[name]) }) {
			kind = "time"
		}
		fields = append(fields, contract.Field{Name: name, Type: contract.Type{Kind: kind}})
	}
	return &program.Procedure{
		Procedure: &contract.Procedure{Name: load.Name.Text, Rows: &contract.Rows{Of: "articles", Fields: fields}},
		Lacks:     lacks,
	}
}

// isDay tells whether a text is a day of the calendar, such as 2026-01-31.
func isDay(text string) bool {
	_, err := time.Parse(time.DateOnly, text)
	return err == nil
}

// isInside tells whether a path stays in the folder of the program.
func (c *checker) isInside(name program.Name) bool {
	if name.Text == "" {
		return false
	}
	if clean := path.Clean(name.Text); path.IsAbs(clean) || clean == ".." || strings.HasPrefix(clean, "../") {
		c.wrong(name.Place, "a file is named from the folder of the program, and stands in it")
		return false
	}
	return true
}

func (c *checker) picture(file program.Name) {
	if c.isInside(file) && !c.beside.HasFile(file.Text) {
		c.wrong(file.Place, "%s isn't in the folder of the program", file.Text)
	}
}

// article looks for a Markdown file. One that is named by a parameter is known only later, so its folder has to be there.
func (c *checker) article(screen string, file program.Name, params []*program.Param) {
	c.holes(screen, file, params)
	before, _, hasHole := strings.Cut(file.Text, "{")
	if !hasHole {
		c.picture(file)
		return
	}
	folder := path.Dir(before + "x")
	if c.isInside(program.Name{Text: folder, Place: file.Place}) && len(c.beside.Articles(folder)) == 0 {
		c.wrong(file.Place, "%s has no Markdown files", folder)
	}
}
