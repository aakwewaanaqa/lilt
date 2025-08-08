package main

import (
	"os"
	"ponito/lilt/commands"
)

func main() {
	var err error

	ls, lsCmd := commands.LsCmd()

	switch os.Args[1] {
	case "ls":
		if err = ls.Parse(os.Args[2:]); err != nil {
			panic(err)
			return
		}
		lsCmd()
	}

	_, err = commands.Out.Flush()
	if err != nil {
		panic(err)
	}
}
