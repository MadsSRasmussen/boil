package commands

import (
	"context"
	"fmt"

	"go.studsgaard.dev/boil/internal/cli"
)

type version struct {
	version string
}

func NewVersion(ver string) *version {
	return &version{
		version: ver,
	}
}

func (v *version) Name() string { return "version" }

func (v *version) Description() string { return "Prints version" }

func (v *version) Run(ctx context.Context, env *cli.Env, args []string) error {
	fmt.Fprintln(env.Stdout, v.version)
	return nil
}
