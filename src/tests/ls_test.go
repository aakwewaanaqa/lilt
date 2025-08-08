package tests

import (
	"os"
	"ponito/lilt/commands"
	"testing"
)

func TestLs(t *testing.T) {
	var (
		err error
		out string
	)

	err = os.Mkdir("bin", 0755)
	err = os.Chdir("bin")

	ignores := []byte("*.env")
	err = os.WriteFile(".gitignore", ignores, 0644)

	env := []byte("SECRET=some secret")
	err = os.WriteFile(".env", env, 0644)

	txt := []byte("Hello World!")
	err = os.WriteFile("hello.txt", txt, 0644)

	ls, lsCmd := commands.LsCmd()
	err = ls.Parse([]string{"-f", "-d", "-ignore-file", ".gitignore"})
	NoError(err)

	lsCmd()
	out = commands.Out.String()

	AssertContains(out, "hello.txt")
	AssertContains(out, "bin")
	AssertNotContains(out, ".env")
}
