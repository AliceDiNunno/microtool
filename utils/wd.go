package utils

import (
	"path/filepath"

	log "github.com/sirupsen/logrus"
)

type WorkingDirectory struct {
	wd string
}

func NewWorkingDirectory(wd string) *WorkingDirectory {
	log.Info("Working directory default set to: " + wd)
	return &WorkingDirectory{
		wd: wd,
	}
}

func (w *WorkingDirectory) SetWorkingDirectory(wd string) {
	wd = filepath.Clean(wd)
	w.wd = wd

	log.Info("Working directory overridden to: " + w.wd)
}

func (w *WorkingDirectory) GetWorkingDirectory() string {
	return w.wd
}
