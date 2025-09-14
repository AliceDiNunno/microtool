package tidy

import (
	"context"

	"github.com/AliceDiNunno/microtool/commands/list"
	"github.com/AliceDiNunno/microtool/domain"
	"github.com/AliceDiNunno/microtool/mod"
	"github.com/AliceDiNunno/microtool/utils"

	log "github.com/sirupsen/logrus"
	v3 "github.com/urfave/cli/v3"
)

type Tidy struct {
	workingDirectory *utils.WorkingDirectory

	list list.List
}

func NewTidyCommand(wd *utils.WorkingDirectory, list list.List) Tidy {
	return Tidy{
		workingDirectory: wd,
		list:             list,
	}
}

func (l Tidy) TidyProjectsCommands() *v3.Command {
	return &v3.Command{
		Name:        "tidy",
		Description: "Run go mod tidy on all projects",
		Action: func(ctx context.Context, command *v3.Command) error {
			return l.TidyProjects(ctx, command)
		},
	}
}

func (l Tidy) TidyProjectsWithList(ctx context.Context, command *v3.Command, projects []domain.Project) error {
	for _, project := range projects {
		err := mod.SaveGoMod(project)
		if err != nil {
			return err
		}

		err = mod.TidyGoMod(ctx, project)
		if err != nil {
			log.Error(err)
			log.Warning("Failed to tidy up gomod: ", project.Path+"/go.mod")
		}
	}

	return nil
}

func (l Tidy) TidyProjects(ctx context.Context, command *v3.Command) error {
	projects, err := l.list.ListProjects(ctx, command)

	if err != nil {
		return err
	}

	return l.TidyProjectsWithList(ctx, command, projects)
}
