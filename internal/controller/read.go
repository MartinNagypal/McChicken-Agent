package controller

import "os/exec"

func ReadContainerName(src string) (string, error) {
	cmd := exec.Command("sh", "-c", "docker compose config --services | head -n 1")
	cmd.Dir = src
	out, err := cmd.Output()
	if err != nil {
		return "", err
	}
	return string(out), nil
}
