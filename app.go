package main

import (
	"context"
	"os"

	"github.com/AliceDiNunno/microtool/commands"
	"github.com/AliceDiNunno/microtool/utils"

	log "github.com/sirupsen/logrus"
	v3 "github.com/urfave/cli/v3"
)

type App struct {
	workingDirectory *utils.WorkingDirectory
	commands         commands.Commands
}

func (a *App) Run() {
	wd, err := os.Getwd()
	if err != nil {
		log.WithError(err).Error("Unable to get working directory")
	}

	wapp := utils.NewWorkingDirectory(wd)
	a.workingDirectory = wapp

	cmds := commands.NewCommands(wapp)
	a.commands = cmds

	cmd := &v3.Command{
		Name:        "microtool",
		Authors:     []any{"Alice DI NUNNO"},
		Description: "Microtool provides go microservices with different tools to ease the work on different microservices",

		Flags: a.flags(wd),
		Before: func(ctx context.Context, command *v3.Command) (context.Context, error) {
			if a.workingDirectory.GetWorkingDirectory() == "" {
				a.workingDirectory.SetWorkingDirectory(wd)
			}

			return ctx, nil
		},
		Commands: cmds.Commands(),
	}

	if err := cmd.Run(context.Background(), os.Args); err != nil {
		log.Fatal(err)
	}
}

func NewApp() App {
	return App{}
}
