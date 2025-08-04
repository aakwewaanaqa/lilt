package commands

import (
	"bufio"
	"flag"
	"github.com/danwakefield/fnmatch"
	"os"
	"path/filepath"
	"strings"
)

var (
	f          = false
	d          = false
	ignoreFile = ""
	mode       = fnmatch.FNM_PATHNAME
)

func ls() {
	patterns := make([]string, 0)

	if ignoreFile != "" {
		file, err := os.Open(ignoreFile)
		if err != nil {
			panic(err)
		}

		defer func(file *os.File) {
			err := file.Close()
			if err != nil {
				panic(err)
			}
		}(file)

		scanner := bufio.NewScanner(file)
		for scanner.Scan() {
			line := scanner.Text()
			trimmed := strings.TrimLeft(line, " ")
			trimmed = strings.TrimRight(trimmed, " ")
			if trimmed[0] == '#' {
				continue
			}

			patterns = append(patterns, trimmed)
		}
	}

	dirs, err := os.ReadDir(".")
	if err != nil {
		panic(err)
	}

	if !d && !f {
		f = true
	}

	for _, dir := range dirs {

		if !f && !dir.IsDir() {
			continue
		}
		if !d && dir.IsDir() {
			continue
		}

		absDir, err := filepath.Abs(dir.Name())
		if err != nil {
			panic(err)
		}

		if len(patterns) > 0 {
			shouldPrint := true

			for _, pattern := range patterns {
				matched := fnmatch.Match(pattern, absDir, mode)
				if matched {
					shouldPrint = false
					break
				}
			}

			if !shouldPrint {
				continue
			}
		}

		println(absDir)
	}
}

func LsCmd() (set *flag.FlagSet, cmd func()) {
	set = flag.NewFlagSet("ls", flag.ExitOnError)
	set.BoolVar(&f, "f", false, "f for listing file")
	set.BoolVar(&d, "d", false, "d for listing directory")
	set.StringVar(&ignoreFile, "ignore-file", "", "ignore file like .gitignore")

	cmd = ls
	return
}
