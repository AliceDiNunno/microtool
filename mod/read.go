package mod

import (
	"errors"
	"os"

	"github.com/AliceDiNunno/microtool/domain"

	"golang.org/x/mod/modfile"
)

func ReadGoMod(path string) (domain.Project, error) {
	gomodLocation := path + "/go.mod"
	data, err := os.ReadFile(gomodLocation)
	if err != nil {
		return domain.Project{}, errors.New("unable to read go.mod in " + gomodLocation + ": " + err.Error())
	}

	goModContent, err := modfile.Parse(gomodLocation, data, nil)
	if err != nil {
		return domain.Project{}, errors.New("unable to parse go.mod in " + gomodLocation + ": " + err.Error())
	}

	dependencies := []string{}
	if goModContent.Module == nil {
		return domain.Project{}, errors.New("invalid gomod content")
	}

	requires := goModContent.Require
	for _, require := range requires {
		dependencies = append(dependencies, require.Mod.Path)
	}

	prj := domain.Project{
		Name: goModContent.Module.Mod.Path,
		Path: path,

		Dependencies: dependencies,
		Modfile:      goModContent,
	}

	return prj, nil

}
