package controller

import "os/exec"
import "strings"

func ReadServiceName(src string) (string, error) {
	cmd := exec.Command("sh", "-c", "docker compose config --services | head -n 1")
	cmd.Dir = src
	out, err := cmd.Output()
	if err != nil {
		return "", err
	}
	cleaned := strings.Split(string(out), "\n")
	return cleaned[0], nil
}
