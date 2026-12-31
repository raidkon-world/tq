package main

import (
	"os"
	"testing"
)

func TestMainRuns(t *testing.T) {
	oldExit := exit
	oldArgs := os.Args
	defer func() {
		exit = oldExit
		os.Args = oldArgs
	}()
	var code int
	exit = func(c int) { code = c }
	os.Args = []string{"tq", "-n", "-c", "1+2"}
	main()
	if code != 0 {
		t.Fatalf("code %d", code)
	}
}
