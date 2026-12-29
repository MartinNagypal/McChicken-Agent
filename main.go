package main

import (
	"fmt"
	"log"
	"mchicken_agent/internal/controller"
)

const src = "/mnt/serverData/mcDomiCreate/"

func main() {
	out, err := controller.Start(src)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Print(out)
}
