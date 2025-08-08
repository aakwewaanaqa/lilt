package tests

import (
	"fmt"
	"testing"
)
import "github.com/danwakefield/fnmatch"

func testMatch(pattern string, path string, mode int, want bool) {
	m := fnmatch.Match(pattern, path, mode)
	if m != want {
		err := fmt.Sprintf("match failed for %v %v in %d -> %v", pattern, path, mode, want)
		panic(err)
	}
}

func TestFnm(t *testing.T) {
	testMatch("*.go", "main.go", fnmatch.FNM_LEADING_DIR, true)
	testMatch("*.go", "/a/b/c/main.go", fnmatch.FNM_LEADING_DIR, true)
	testMatch("*.go", "/a/b/c/.go", fnmatch.FNM_LEADING_DIR, true)
}
