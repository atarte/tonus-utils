package utils

import "os/exec"

type Context struct {
	IsInsomnia   bool
	StopInsomnia *exec.Cmd
}
