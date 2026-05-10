package main

import (
	"context"
	"fmt"
	"os"

	"go.studsgaard.dev/boil/internal/cli"
	"go.studsgaard.dev/boil/internal/cli/commands"
)

func main() {
	app := cli.New()

	app.Register(commands.NewList())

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
