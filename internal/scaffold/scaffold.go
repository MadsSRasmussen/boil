package scaffold

import (
	"errors"
	"fmt"
	"html/template"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"strings"
)

func Scaffold(tmplsFS fs.FS, root, dest, name string, vars map[string]string) error {
	data := maps.Clone(vars)
	if _, ok := data["Name"]; ok {
		return errors.New("reserved variable name: Name")
	}
	data["Name"] = name

	return fs.WalkDir(tmplsFS, root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		outPath := filepath.Join(dest, strings.TrimPrefix(path, root))

		if d.IsDir() {
			return os.MkdirAll(outPath, 0755)
		}

		content, err := fs.ReadFile(tmplsFS, path)
		if err != nil {
			return fmt.Errorf("read file: %w", err)
		}
		tmpl, err := template.New(path).Parse(string(content))
		if err != nil {
			return fmt.Errorf("template parse: %w", err)
		}

		outPath = strings.TrimSuffix(outPath, ".tmpl")

		f, err := os.Create(outPath)
		if err != nil {
			return fmt.Errorf("create file: %w", err)
		}

		if err := tmpl.Execute(f, data); err != nil {
			f.Close()
			os.Remove(outPath)
			return err
		}

		return f.Close()
	})
}
