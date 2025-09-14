package list

import (
	"context"
	"os"

	"github.com/AliceDiNunno/microtool/domain"
	"github.com/AliceDiNunno/microtool/mod"
	"github.com/AliceDiNunno/microtool/utils"

	log "github.com/sirupsen/logrus"
	v3 "github.com/urfave/cli/v3"
)

type List struct {
	workingDirectory *utils.WorkingDirectory
}

func NewListCommand(wd *utils.WorkingDirectory) List {
	return List{
		wd,
	}
}

func (l List) ListProjectsCommands() *v3.Command {
	return &v3.Command{
		Name:        "list",
		Usage:       "[on, off]",
		Description: "Replace packages for local run",
		Action: func(ctx context.Context, command *v3.Command) error {
			_, err := l.ListProjects(ctx, command)
			return err
		},
	}
}

func (l List) ListProjects(ctx context.Context, command *v3.Command) ([]domain.Project, error) {
	wd := l.workingDirectory.GetWorkingDirectory()
	log.Info("user " + wd)
	projects, err := l.enumerateProjects(wd)
	if err != nil {
		return nil, err
	}

	return projects, nil
}

func (l List) enumerateProjects(path string) ([]domain.Project, error) {
	entries, err := os.ReadDir(path)
	if err != nil {
		return nil, err
	}

	var projects []domain.Project
	for _, e := range entries {
		if e.IsDir() {
			foundProjects, err := l.enumerateProjects(path + "/" + e.Name())
			if err != nil {
				return nil, err
			}

			projects = append(projects, foundProjects...)
		}

		if e.Name() == "go.mod" {
			project, err := mod.ReadGoMod(path)
			if err != nil {
				return nil, err
			}

			log.Info("Found project: ", project.Name)
			projects = append(projects, project)
		}
	}

	return projects, nil
}
