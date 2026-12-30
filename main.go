package main

import (
	"fmt"
	"mchicken_agent/internal/controller"
	"os"
)

const src = "/mnt/serverData/mcDomiCreate/"

func main() {
	args := os.Args[1:]
	server, _ := controller.NewServer(src)
	fmt.Println(runCmd(args, server))
}

func runCmd(args []string, server controller.Server) string {
	if args[0] == "start" {
		out, _ := server.Start()
		return string(out)
	} else if args[0] == "stop" {
		out, _ := server.Stop()
		return string(out)
	} else if args[0] == "restart" {
		out, _ := server.Restart()
		return string(out)
	} else if args[0] == "service" {
		return server.GetServiceName()
	} else if args[0] == "players" {
		curr, maximum, _ := server.GetPlayerCount()
		return fmt.Sprintf("current: %d \n max: %d \n", curr, maximum)
	}
	return "error"
}
