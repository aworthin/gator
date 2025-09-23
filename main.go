package main

import (
	"fmt"
	"log"

	"github.com/aworthin/gator/internal/config"
)

func main() {
	fmt.Println("Hello world")

	cfg, err := config.Read()
	if err != nil {
		log.Fatal(err)
	}

	cfg.SetUser("Andy")

	cfg2, err := config.Read()
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println(cfg2)
}
