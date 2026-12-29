package controller

import "os/exec"

func Start(src string) ([]byte, error) {
	cmd := exec.Command("docker", "compose", "up", "-d")
	cmd.Dir = src
	out, err := cmd.CombinedOutput()
	return out, err
}
