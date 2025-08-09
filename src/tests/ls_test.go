package tests

import (
	"fmt"
	"os"
	"ponito/lilt/commands"
	"testing"
)

func setup() {
	NoError(os.MkdirAll("bin", 0755))
	NoError(os.Chdir("bin"))

	ignores := []byte("*.env")
	NoError(os.WriteFile(".gitignore", ignores, 0644))

	env := []byte("SECRET=some secret")
	NoError(os.WriteFile(".env", env, 0644))

	txt := []byte("Hello World!")
	NoError(os.WriteFile("hello.txt", txt, 0644))

	NoError(os.MkdirAll("folder1", 0755))
	NoError(os.Chdir("folder1"))

	NoError(os.WriteFile("verse1.txt", []byte(RandomVerse()), 0644))
	NoError(os.Chdir(".."))

	return
}

func TestLs(t *testing.T) {

	ls, lsCmd := commands.LsCmd()

	testSet := []struct {
		name   string
		args   []string
		assert func()
	}{
		{
			name: "test -f",
			args: []string{
				"-f", "-ignore-file", ".gitignore",
			},
			assert: func() {
				out := commands.Out.String()

				AssertContains(out, "hello.txt")
				AssertContains(out, "bin")
				AssertNotContains(out, ".env")
				AssertNotContains(out, "folder1")
				fmt.Println(out)
			},
		},
		{
			name: "test -f -R",
			args: []string{
				"-f", "-R", "-ignore-file", ".gitignore",
			},
			assert: func() {
				out := commands.Out.String()
				AssertContains(out, "hello.txt")
				AssertContains(out, "verse1.txt")
				AssertNotContains(out, ".env")
				fmt.Println(out)
			},
		},
	}

	for _, test := range testSet {
		t.Run(test.name, func(t *testing.T) {
			setup()
			NoError(ls.Parse(test.args))
			lsCmd()
			test.assert()
		})
	}
}

func TestLsWithR(t *testing.T) {

}
