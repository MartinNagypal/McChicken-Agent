package main

import (
	"fmt"
	"log"
	"mchicken_agent/internal/controller"
)

const src = "/mnt/serverData/mcDomiCreate/"

func main() {
	fmt.Println("starting...")
	out, err := controller.HandlePower(src, 0)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Print(out)
}
