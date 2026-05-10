package commands

import (
	"context"
	"fmt"

	"go.studsgaard.dev/boil/internal/cli"
)

type commandsLister interface {
	Commands() []cli.Command
}

type help struct {
	lister commandsLister
}

func NewHelp(lister commandsLister) *help {
	return &help{lister: lister}
}

func (h *help) Name() string { return "help" }

func (h *help) Description() string { return "Prints help" }

func (h *help) Run(ctx context.Context, env *cli.Env, args []string) error {
	for _, c := range h.lister.Commands() {
		fmt.Fprintf(env.Stdout, "  - %s\t%s\n", c.Name(), c.Description())
	}

	return nil
}
