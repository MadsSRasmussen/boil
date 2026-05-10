package commands

import (
	"context"
	"fmt"

	"go.studsgaard.dev/boil/internal/cli"
)

type list struct{}

func (l *list) Name() string { return "list" }

func (l *list) Description() string { return "Lists all templates" }

func (l *list) Run(ctx context.Context, env *cli.Env, args []string) error {
	for _, v := range args {
		fmt.Fprintln(env.Stdout, v)
	}

	return nil
}

func NewList() *list { return &list{} }
