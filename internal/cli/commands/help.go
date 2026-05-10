package commands

import (
	"cmp"
	"context"
	"fmt"
	"slices"
	"text/tabwriter"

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
	w := tabwriter.NewWriter(env.Stdout, 0, 0, 2, ' ', 0)

	cmds := h.lister.Commands()
	slices.SortFunc(cmds, func(a, b cli.Command) int {
		return cmp.Compare(a.Name(), b.Name())
	})

	for _, c := range cmds {
		fmt.Fprintf(w, "  - %s\t%s\n", c.Name(), c.Description())
	}

	return w.Flush()
}
