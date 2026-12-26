package main

import (
	"testing"

	"github.com/gloo-foo/cli/clitest"
)

func TestProgram(t *testing.T) {
	const stdin = "b\na\n"
	clitest.Check(t, program(), nil, []clitest.Case{
		{Args: []string{"tr", "a-z", "A-Z"}, Stdin: stdin, Stdout: "B\nA\n"},
		{Args: []string{"-C", "/", "pwd"}, Stdin: stdin, Stdout: "/\n"},
		{
			Args: []string{"-e", "A=1,2", "-e", "B=3", "sh", "-c", "echo \"$A $B\""}, Stdin: stdin, Stdout: "1,2 3\n",
		},
		{Args: []string{"-s", "echo", "a", "|", "tr", "a", "b"}, Stdin: stdin, Stdout: "b\n"},
		{Args: []string{"--shell", "sh", "exit", "3"}, Stdin: stdin, Stderr: "exit status 3", Status: 1},
		{Args: []string{"--ignore-errors", "sh", "-c", "exit 3"}, Stdin: stdin},
		{Args: []string{"-q", "sh", "-c", "echo x >&2; echo y"}, Stdin: stdin, Stdout: "y\n"},
		{Stdin: stdin, Stderr: "missing operand", Status: 1},
	})
}

func TestMain_Version(t *testing.T) { clitest.CheckMain(t, main) }
