package main

import (
	"fmt"
	"log"
	"mchicken_agent/internal/controller"
)

const src = "/mnt/serverData/mcDomiCreate/"

func main() {
	fmt.Println("starting...")
	out, err := controller.Stop(src)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Print(out)
}
