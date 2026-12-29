package main

import (
	"fmt"
	"mchicken_agent/internal/controller"
)

const src = "/mnt/serverData/mcDomiCreate/"

func main() {
	server := controller.NewServer(src)
	out, _ := server.Start()
	fmt.Print(out)
}
