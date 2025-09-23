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
	fmt.Printf("Read config: %+v\n", cfg)

	err = cfg.SetUser("Andy")
	if err != nil {
		log.Fatal(err)
	}

	cfg2, err := config.Read()
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("Read config again: %+v\n", cfg2)
}
