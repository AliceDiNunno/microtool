package devmode

import (
	"context"

	"github.com/AliceDiNunno/microtool/commands/list"
	"github.com/AliceDiNunno/microtool/commands/tidy"
	"github.com/AliceDiNunno/microtool/domain"
	"github.com/AliceDiNunno/microtool/mod"

	log "github.com/sirupsen/logrus"
	v3 "github.com/urfave/cli/v3"
)

type DevMode struct {
	list list.List
	tidy tidy.Tidy
}

func NewDevCommand(list list.List) DevMode {
	return DevMode{
		list: list,
	}
}

func (d *DevMode) DevModeCommands() *v3.Command {
	return &v3.Command{
		Name:        "dev",
		Usage:       "[on, off]",
		Description: "Replace packages for local run",
		Commands: []*v3.Command{
			{
				Name:        "on",
				Aliases:     []string{"enable", "on", "yes"},
				Description: "Recursively add replace directives for each go.mod in the subfolders whose dependencies can also be found from the root",
				Action:      d.enableDevMode,
			},
			{
				Name:        "off",
				Description: "Remove all replace directives",
				Action:      d.disableDevMode,
			},
		},
	}
}

func (d *DevMode) enableDevMode(ctx context.Context, command *v3.Command) error {
	projects, err := d.list.ListProjects(ctx, command)

	for _, project := range projects {
		prj := project.Modfile

		modified := false
		dependencies := project.Dependencies
		for _, dependency := range dependencies {
			for _, project2 := range projects {
				if dependency == project2.Name {
					log.Info("Link " + project.Name + " to dependency " + project2.Name)
					err := prj.AddReplace(project2.Name, "", project2.Path+"/", "")
					modified = true

					if err != nil {
						return err
					}
				}
			}
		}

		formattedFile, err := prj.Format()
		if err != nil {
			return err
		}

		_ = formattedFile

		if modified {
			err = mod.SaveGoMod(project)
			if err != nil {
				return err
			}
		}

		err = mod.TidyGoMod(ctx, project)
		if err != nil {
			log.Error(err)
			log.Warning("Failed to tidy up gomod: ", project.Path+"/go.mod")
		}
	}

	return err
}

func (d *DevMode) disableDevMode(ctx context.Context, command *v3.Command) error {
	projects, err := d.list.ListProjects(ctx, command)

	var modifiedProjects []domain.Project
	for _, project := range projects {
		prj := project.Modfile

		modified := false
		dependencies := project.Dependencies
		for _, dependency := range dependencies {
			for _, project2 := range projects {
				if dependency == project2.Name {
					log.Info("remove Link " + project.Name + " to dependency " + project2.Name)
					err := prj.DropReplace(project2.Name, "")
					modified = true

					if err != nil {
						return err
					}
				}
			}
		}

		if modified {
			modifiedProjects = append(modifiedProjects, project)
		}

		err := d.tidy.TidyProjectsWithList(ctx, command, modifiedProjects)
		if err != nil {
			return err
		}
	}

	return err
}
