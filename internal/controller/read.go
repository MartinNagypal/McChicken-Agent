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
	//exeecute cmd
	cmd := exec.Command("docker", "compose", "config", "--services")
	cmd.Dir = src
	out, err := cmd.Output()
	if err != nil {
		return "", err
	}
	//split services into clean strings
	cleaned := strings.Split(string(out), "\n")
	return cleaned[0], nil //return first
}

func CheckIfComposeExists(src string) error {
	_, err := execute(src, "ps") //run docker compose ps -> return error if compose doesnt exist
	return err
}

func ReadUserCount(server Server) (int, int, error) {
	cmd := exec.Command("docker", "compose", "exec", "-T", server.service, "rcon-cli", "list") //mc player list
	cmd.Dir = server.src
	out, err := cmd.CombinedOutput()
	if err != nil {
		return 0, 0, fmt.Errorf("%w\nError: %s", err, string(out))
	}
	find := regexp.MustCompile(`There are (\d+) of a max of (\d+) players online`) //find current and max placer cnt using regex
	match := find.FindStringSubmatch(string(out))
	if match == nil {
		return 0, 0, errors.New("Regex failed findig player count")
	}
	//convert strings to int
	current, _ := strconv.Atoi(match[1])
	maxPlayers, _ := strconv.Atoi(match[2])
	return current, maxPlayers, nil
}
