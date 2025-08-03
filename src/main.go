package main

import (
	"os"
	"ponito/lilt/commands"
)

func main() {
	ls, lsFunc := commands.LsCmd()

	switch os.Args[1] {
	case "ls":
		err := ls.Parse(os.Args[2:])
		if err != nil {
			panic(err)
		}
		lsFunc()
	}
}
