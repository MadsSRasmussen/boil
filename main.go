package main

import (
	"context"
	"fmt"
	"os"

	"go.studsgaard.dev/boil/assets"
	"go.studsgaard.dev/boil/internal/cli"
	"go.studsgaard.dev/boil/internal/cli/commands"
)

var version = "dev"

func main() {

	reg := cli.NewRegistry()

	/* Register top level commands */
	reg.Register(commands.NewVersion(version))
	reg.Register(commands.NewHelp(reg))

	reg.Register(commands.NewList(assets.TemplateFS))
	reg.Register(commands.NewNew(assets.TemplateFS))

	app := cli.NewApp(reg)

	env := &cli.Env{
		Stdin:  os.Stdin,
		Stdout: os.Stdout,
		Stderr: os.Stderr,
	}

	if err := app.Run(context.Background(), env, os.Args[1:]); err != nil {
		fmt.Fprintln(env.Stderr, err)
		os.Exit(1)
	}
}
