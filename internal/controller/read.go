package controller

import (
	"errors"
	"os/exec"
	"regexp"
	"strconv"
)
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

func ReadUserCount(server Server) (int, int, error) {
	cmd := exec.Command("docker", "compose", "exec", "-T", server.service, "rcon-cli", "list")
	cmd.Dir = server.src
	out, err := cmd.Output()
	if err != nil {
		return 0, 0, err
	}
	find := regexp.MustCompile(`There are (\d+) of a max of (\d+) players online`)
	match := find.FindStringSubmatch(string(out))
	if match == nil {
		return 0, 0, errors.New("Regex failed findig player count")
	}
	current, _ := strconv.Atoi(match[1])
	max, _ := strconv.Atoi(match[2])
	return current, max, nil
}
