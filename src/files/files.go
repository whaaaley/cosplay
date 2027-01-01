// Package files reads programs from folders, and writes what is made of them.
package files

import (
	"errors"
	"fmt"
	"io/fs"
	"path/filepath"
	"slices"
	"strings"

	"github.com/whaaaley/cosplay/src/checker"
	"github.com/whaaaley/cosplay/src/contract"
	"github.com/whaaaley/cosplay/src/program"
	"github.com/whaaaley/cosplay/src/reader"
	"github.com/whaaaley/cosplay/src/tree"
)

// ending is how the name of a file of a program ends.
const ending = ".cosplay"

// Folders gives the folder of each program that the paths name, once. A file stands for the folder it is in.
func Folders(from string, paths []string) ([]string, error) {
	var folders []string
	for _, path := range paths {
		folder := path
		if !filepath.IsAbs(folder) {
			folder = filepath.Join(from, path)
		}
		if isFile(folder) && strings.HasSuffix(folder, ending) {
			folder = filepath.Dir(folder)
		}
		if found, err := programsIn(folder); err != nil || len(found) == 0 {
			return nil, fmt.Errorf("there is no program in %s", path)
		}
		if !slices.Contains(folders, folder) {
			folders = append(folders, folder)
		}
	}
	return folders, nil
}

// Result is what came out so far.
type Result struct {
	// Program is the last one that was checked.
	Program *program.Program
	// Files counts those of the programs, and Mistaken those with a mistake.
	Files, Mistaken int
	Mistakes        []string
}

// Check reads the program in a folder, with the contracts it takes from, and adds its mistakes.
func (r *Result) Check(folder string) error {
	names, err := programsIn(folder)
	if err != nil {
		return err
	}
	var read []*program.File
	contracts := checker.Contracts{}
	for _, name := range names {
		text, err := textOf(filepath.Join(folder, name))
		if err != nil {
			return err
		}
		lines, mistakes := reader.Read(string(text))
		file := program.Read(strings.TrimSuffix(name, ending), lines)
		file.Mistakes = append(mistakes, file.Mistakes...)
		read = append(read, file)
		for _, from := range file.From {
			if err := r.contract(folder, from.Domain.Text, contracts); err != nil {
				return err
			}
		}
	}
	r.Files += len(read)
	made, mistakes := checker.Check(read, contracts, beside(folder))
	r.Program = made
	r.add(mistakes)
	return nil
}

// Told gives a mistake with the name of its file.
func Told(one tree.Mistake) string {
	one.File += ending
	return one.String()
}

func (r *Result) add(mistakes []tree.Mistake) {
	file := ""
	for _, one := range mistakes {
		if one.File != file {
			file = one.File
			r.Mistaken++
		}
		r.Mistakes = append(r.Mistakes, Told(one))
	}
}

// contract reads the contract of a domain, unless it was read before. One with mistakes stands there without a value.
func (r *Result) contract(folder, domain string, contracts checker.Contracts) error {
	if _, ok := contracts[domain]; ok || domain == "" {
		return nil
	}
	name := domain + ".json"
	text, err := textOf(filepath.Join(folder, name))
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	read, mistakes := contract.Read(name, text)
	if len(mistakes) > 0 {
		contracts[domain] = nil
		r.Mistakes = append(r.Mistakes, mistakes...)
		r.Mistaken++
		return nil
	}
	contracts[domain] = &read
	return nil
}
