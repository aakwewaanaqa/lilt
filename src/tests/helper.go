package tests

import (
	"fmt"
	"strings"
)

func NoError(err error) {
	if err != nil {
		panic(err)
	}
}

func AssertContains(s string, substr string) {
	if !strings.Contains(s, substr) {
		panic(fmt.Sprintf("string %s does not contain %s", s, substr))
	}
}

func AssertNotContains(s string, substr string) {
	if strings.Contains(s, substr) {
		panic(fmt.Sprintf("string %s contains %s", s, substr))
	}
}
