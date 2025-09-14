package domain

import "golang.org/x/mod/modfile"

type Project struct {
	Name string
	Path string

	Dependencies []string

	Modfile *modfile.File
}

type DependencyTree struct {
	Project *Project

	Dependencies []*Project
}
