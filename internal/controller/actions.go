package controller

import (
	"fmt"
	"os/exec"
	"strings"
)

func execute(src string, args ...string) (string, error) {
	cmds := append([]string{"compose"}, args...) //appends given arguments to compose
	cmd := exec.Command("docker", cmds...)       //run docker with given arguments
	cmd.Dir = src
	out, err := cmd.CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("%w: %s", err, strings.TrimSpace(string(out)))
	}
	return string(out), nil
}
