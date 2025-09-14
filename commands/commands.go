package commands

import (
	"github.com/AliceDiNunno/microtool/commands/devmode"
	"github.com/AliceDiNunno/microtool/commands/list"
	"github.com/AliceDiNunno/microtool/commands/tidy"
	"github.com/AliceDiNunno/microtool/utils"

	v3 "github.com/urfave/cli/v3"
)

type Commands struct {
	devmode devmode.DevMode
	list    list.List
	tidy    tidy.Tidy
}

func NewCommands(workingDirectory *utils.WorkingDirectory) Commands {
	listCommand := list.NewListCommand(workingDirectory)
	devmodeCommand := devmode.NewDevCommand(listCommand)
	tidyCommand := tidy.NewTidyCommand(workingDirectory, listCommand)
	return Commands{
		list:    listCommand,
		devmode: devmodeCommand,
		tidy:    tidyCommand,
	}
}

// MARK: Commands Definition
func (c Commands) Commands() []*v3.Command {
	return []*v3.Command{
		c.list.ListProjectsCommands(),
		c.devmode.DevModeCommands(),
		c.tidy.TidyProjectsCommands(),
	}
}
