package commands

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"strings"

	"github.com/danwakefield/fnmatch"
)

var (
	f          = false
	d          = false
	r          = false
	ignoreFile = ""
	mode       = fnmatch.FNM_LEADING_DIR
)

func lsInDir(wDir string) {
	var (
		patterns = make([]string, 0)
		dirs     []os.DirEntry
		err      error
	)

	if ignoreFile != "" {
		var (
			file    *os.File
			scanner *bufio.Scanner
		)

		file, err = os.Open(ignoreFile)
		if err != nil {
			panic(err)
		}

		defer func(file *os.File) {
			err := file.Close()
			if err != nil {
				panic(err)
			}
		}(file)

		scanner = bufio.NewScanner(file)
		for scanner.Scan() {
			line := strings.TrimSpace(scanner.Text())
			if line[0] == '#' {
				continue
			}

			patterns = append(patterns, line)
		}
	}

	dirs, err = os.ReadDir(wDir)
	if err != nil {
		fmt.Println(wDir, err)
		panic(err)
	}

	if !d && !f {
		f = true
	}

	for _, dir := range dirs {

		if dir.IsDir() {
			if r {
				lsInDir(path.Join(wDir, dir.Name()))
			}

			if !d {
				continue
			}
		} else {
			if !f {
				continue
			}
		}

		var absDir string
		absDir, err = filepath.Abs(dir.Name())
		if err != nil {
			panic(err)
		}

		if len(patterns) > 0 {
			shouldPrint := true

			for _, pattern := range patterns {
				if fnmatch.Match(pattern, absDir, mode) {
					shouldPrint = false
					break
				}
			}

			if !shouldPrint {
				continue
			}
		}

		_, err = Out.Write([]byte(absDir + "\n"))
		if err != nil {
			panic(err)
		}
	}
}

func ls() {
	lsInDir(".")
}

func LsCmd() (set *flag.FlagSet, cmd func()) {
	set = flag.NewFlagSet("ls", flag.ExitOnError)
	set.BoolVar(&f, "f", false, "f for listing file")
	set.BoolVar(&d, "d", false, "d for listing directory")
	set.BoolVar(&r, "R", false, "R for recursively")
	set.StringVar(&ignoreFile, "ignore-file", "", "ignore file like .gitignore")

	cmd = ls
	return
}
