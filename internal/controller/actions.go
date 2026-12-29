package controller

import (
	"errors"
	"os/exec"
)

func Start(src string) (string, error) {
	cmd := exec.Command("docker", "compose", "up", "-d")
	cmd.Dir = src
	out, err := cmd.CombinedOutput()
	return string(out), err
}

func Stop(src string) (string, error) {
	cmd := exec.Command("docker", "compose", "down")
	cmd.Dir = src
	out, err := cmd.CombinedOutput()
	return string(out), err
}

func restart(src string) (string, error) {
	cmd := exec.Command("docker", "compose", "restart")
	cmd.Dir = src
	out, err := cmd.CombinedOutput()
	return string(out), err
}

// 0:start 1:stop 2:restart
func HandlePower(src string, mode int) (string, error) {
	var cmd *exec.Cmd
	switch mode {
	case 0:
		cmd = exec.Command("docker", "compose", "up", "-d")
	case 1:
		cmd = exec.Command("docker", "compose", "down")
	case 2:
		cmd = exec.Command("docker", "compose", "restart")
	default:
		err := errors.New("Wrong Mode parameter")
		return "", err
	}
	cmd.Dir = src
	out, err := cmd.CombinedOutput()
	return string(out), err
}
