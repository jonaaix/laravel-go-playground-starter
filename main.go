package main

import (
	"fmt"
	"os"

	laravel "go.laravel.com"

	"app/bootstrap"
	"app/commands"
)

func main() {
	if err := commands.RefuseDestructive(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	laravel.Run(bootstrap.Options())
}
