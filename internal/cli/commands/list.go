package commands

import (
	"context"
	"fmt"
	"io/fs"

	"go.studsgaard.dev/boil/internal/cli"
)

type list struct {
	templates fs.FS
}

func NewList(fs fs.FS) *list {
	return &list{templates: fs}
}

func (l *list) Name() string { return "list" }

func (l *list) Description() string { return "Lists all templates" }

func (l *list) Run(ctx context.Context, env *cli.Env, args []string) error {
	dirs, err := fs.ReadDir(l.templates, "templates")
	if err != nil {
		return fmt.Errorf("read dir: %w", err)
	}

	for _, d := range dirs {
		fmt.Fprintln(env.Stdout, d.Name())
	}

	return nil
}
