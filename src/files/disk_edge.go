package files

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/whaaaley/cosplay/src/packed"
)

// programsIn gives the names of the programs' files in a folder, by the alphabet.
func programsIn(folder string) ([]string, error) {
	entries, err := os.ReadDir(folder)
	if err != nil {
		return nil, fmt.Errorf("read the folder %s: %w", folder, err)
	}
	var names []string
	for _, one := range entries {
		if !one.IsDir() && strings.HasSuffix(one.Name(), ending) {
			names = append(names, one.Name())
		}
	}
	return names, nil
}

func isFile(path string) bool {
	about, err := os.Stat(path)
	return err == nil && !about.IsDir()
}

func textOf(path string) ([]byte, error) {
	text, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", path, err)
	}
	return text, nil
}

// markdownIn gives the text of each Markdown file in a folder, by its name. A folder that can't be read has none.
func markdownIn(folder string) map[string]string {
	texts := map[string]string{}
	entries, err := os.ReadDir(folder)
	if err != nil {
		return texts
	}
	for _, one := range entries {
		if one.IsDir() || !strings.HasSuffix(one.Name(), ".md") {
			continue
		}
		if text, err := os.ReadFile(filepath.Join(folder, one.Name())); err == nil {
			texts[one.Name()] = string(text)
		}
	}
	return texts
}

// Write puts a built program into the file called name, which may hold an earlier one and nothing else.
func Write(path, name string, bytes []byte) error {
	if !strings.HasSuffix(name, ".program") {
		return fmt.Errorf("%s doesn't end in .program, so nothing was written", name)
	}
	before, err := os.ReadFile(path)
	isThere := !os.IsNotExist(err)
	if err != nil && isThere {
		return fmt.Errorf("read %s: %w", name, err)
	}
	if isThere && !packed.IsBuilt(before) {
		return fmt.Errorf("%s is there already and is no built program, so nothing was written", name)
	}
	if err := os.WriteFile(path, bytes, 0o644); err != nil {
		return fmt.Errorf("write %s: %w", name, err)
	}
	return nil
}
