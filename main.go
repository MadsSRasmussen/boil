package main

import (
	"context"
	"fmt"
	"os"

	"go.studsgaard.dev/boil/internal/cli"
	"go.studsgaard.dev/boil/internal/cli/commands"
	"go.studsgaard.dev/boil/internal/cli/config"
)

var version = resolveVersion()

func main() {

	reg := cli.NewRegistry()

	/* Register top level commands */
	reg.Register(commands.NewVersion(version))
	reg.Register(commands.NewHelp(reg))

	reg.Register(commands.NewList())
	reg.Register(commands.NewNew())

	app := cli.NewApp(reg)

	confPath, err := config.DefaultPath()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	conf, err := config.NewConfig(confPath)
	if err != nil {
		if os.IsNotExist(err) {
			conf = &config.Config{}
		} else {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	}

	env := &cli.Env{
		Stdin:  os.Stdin,
		Stdout: os.Stdout,
		Stderr: os.Stderr,
		Config: conf,
	}

	if err := app.Run(context.Background(), env, os.Args[1:]); err != nil {
		fmt.Fprintln(env.Stderr, err)
		os.Exit(1)
	}
}
