package controller

import (
	"os/exec"
)

func execute(src string, args ...string) (string, error) {
	cmds := []string{"compose"}
	cmds_args := append(cmds, args...)
	cmd := exec.Command("docker", cmds_args...)
	cmd.Dir = src
	out, err := cmd.CombinedOutput()
	return string(out), err
}
