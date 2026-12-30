package controller

import (
	"errors"
	"fmt"
	"os/exec"
	"regexp"
	"strconv"
)
import "strings"

func ReadServiceName(src string) (string, error) {
	cmd := exec.Command("docker", "compose", "config", "--services")
	cmd.Dir = src
	out, err := cmd.Output()
	if err != nil {
		return "", err
	}
	cleaned := strings.Split(string(out), "\n")
	return cleaned[0], nil
}

func CheckIfComposeExists(src string) error {
	_, err := execute(src, "ps")
	return err
}

func ReadUserCount(server Server) (int, int, error) {
	cmd := exec.Command("docker", "compose", "exec", "-T", server.service, "rcon-cli", "list")
	cmd.Dir = server.src
	out, err := cmd.CombinedOutput()
	if err != nil {
		return 0, 0, fmt.Errorf("%w\nError: %s", err, string(out))
	}
	find := regexp.MustCompile(`There are (\d+) of a max of (\d+) players online`)
	match := find.FindStringSubmatch(string(out))
	if match == nil {
		return 0, 0, errors.New("Regex failed findig player count")
	}
	current, _ := strconv.Atoi(match[1])
	maxPlayers, _ := strconv.Atoi(match[2])
	return current, maxPlayers, nil
}
