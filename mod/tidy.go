package mod

import (
	"context"
	"os"
	"os/exec"

	"github.com/AliceDiNunno/microtool/domain"

	log "github.com/sirupsen/logrus"
)

func TidyGoMod(ctx context.Context, project domain.Project) error {
	log.Info("Running go mod tidy \"", project.Name, "\"...")

	cmd := exec.CommandContext(ctx, "go", "mod", "tidy")
	cmd.Dir = project.Path
	cmd.Env = os.Environ()

	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		return err
	}
	return nil
}
