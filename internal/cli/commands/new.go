package commands

import (
	"context"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"go.studsgaard.dev/boil/internal/cli"
	"go.studsgaard.dev/boil/internal/scaffold"
)

type new struct {
	templates fs.FS
}

func NewNew(fs fs.FS) *new {
	return &new{templates: fs}
}

func (i *new) Name() string { return "new" }

func (i *new) Description() string { return "Writes boilerplate" }

func (i *new) Run(ctx context.Context, env *cli.Env, args []string) error {
	if len(args) < 3 {
		fmt.Fprintln(env.Stderr, "usage: boil new <template> <project-name>")
		return nil
	}

	tmpl := args[1]
	name := args[2]

	cwd, err := os.Getwd()
	if err != nil {
		return fmt.Errorf("get working directory: %w", err)
	}

	var dest string
	if name == "." {
		dest = cwd
		name = filepath.Base(cwd)
	} else {
		dest = filepath.Join(cwd, name)
	}

	return scaffold.Scaffold(i.templates, "templates/"+tmpl, dest, name)
}
