package commands

import (
	"context"
	"fmt"
	"io/fs"

	"go.studsgaard.dev/boil/internal/cli"
)

type list struct{}

func NewList() *list {
	return &list{}
}

func (l *list) Name() string { return "list" }

func (l *list) Description() string { return "Lists all templates" }

func (l *list) Run(ctx context.Context, env *cli.Env, args []string) error {
	dirs, err := fs.ReadDir(env.Config.TemplatesFS, ".")
	if err != nil {
		return fmt.Errorf("read dir: %w", err)
	}

	for _, d := range dirs {
		fmt.Fprintln(env.Stdout, d.Name())
	}

	return nil
}
