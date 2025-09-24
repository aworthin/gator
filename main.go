package main

import (
	"fmt"
	"log"
	"os"

	"github.com/aworthin/gator/internal/config"
)

type state struct {
	cfg *config.Config
}

func main() {
	cfg, err := config.Read()
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Read config: %+v\n", cfg)

	s := state{
		cfg: &cfg,
	}

	cmds := commands{
		commandMap: make(map[string]func(*state, command) error),
	}

	cmds.register("login", handlerLogin)

	if len(os.Args) < 2 {
		log.Fatal("You must have at least 1 argument")
	}

	commandName := os.Args[1]
	commandArgs := os.Args[2:]

	cmd := command{
		name: commandName,
		args: commandArgs,
	}
	err = cmds.run(&s, cmd)
	if err != nil {
		log.Fatal(err)
	}

}
