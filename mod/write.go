package mod

import (
	"os"

	"github.com/AliceDiNunno/microtool/domain"

	log "github.com/sirupsen/logrus"
)

func SaveGoMod(project domain.Project) error {
	gomodLocation := project.Path + "/go.mod"
	log.Info("Saving \"", gomodLocation, "\"...")

	content, err := project.Modfile.Format()
	if err != nil {
		return err
	}

	err = os.WriteFile(gomodLocation, content, 0755)
	if err != nil {
		return err
	}

	return nil
}
