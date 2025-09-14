package main

import (
	"context"
	"strings"

	log "github.com/sirupsen/logrus"
	v3 "github.com/urfave/cli/v3"
)

// MARK: Flag Definition
func (a *App) flags(wd string) []v3.Flag {
	return []v3.Flag{
		&v3.StringFlag{
			Name:    "dir",
			Aliases: []string{"d"},
			Usage:   "Specify the working directory",
			Value:   wd,
			Action:  a.flagSetWorkingDirectory,
		},
		&v3.BoolFlag{
			Name:    "verbose",
			Aliases: []string{"v"},
			Action:  flagSetVerbose,
		},
	}
}

// MARK: Flag logic
func (a *App) flagSetWorkingDirectory(ctx context.Context, command *v3.Command, s string) error {
	if strings.HasPrefix(s, "/") {
		a.workingDirectory.SetWorkingDirectory(s)
		return nil
	}

	a.workingDirectory.SetWorkingDirectory(a.workingDirectory.GetWorkingDirectory() + "/" + s)
	return nil
}

func flagSetVerbose(ctx context.Context, command *v3.Command, b bool) error {
	log.SetReportCaller(b)
	return nil
}
