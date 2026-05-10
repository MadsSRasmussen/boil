package cli

import (
	"context"
	"errors"
	"fmt"
	"io"
)

type App struct {
	commands map[string]Command
}

type Command interface {
	Name() string
	Description() string
	Run(ctx context.Context, env *Env, args []string) error
}

func (a *App) Register(cmd Command) {
	a.commands[cmd.Name()] = cmd
}

func New() *App {
	app := &App{commands: make(map[string]Command)}

	return app
}

type Env struct {
	Stdin  io.Reader
	Stdout io.Writer
	Stderr io.Writer
}

func (a *App) Run(ctx context.Context, env *Env, args []string) error {
	if len(args) == 0 {
		return errors.New("no command specified")
	}

	cmd, ok := a.commands[args[0]]
	if !ok {
		return fmt.Errorf("unknown command: %s", args[0])
	}

	return cmd.Run(ctx, env, args)
}
