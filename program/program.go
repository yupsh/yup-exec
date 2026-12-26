// Package program describes the program yup-exec, which runs a command.
package program

import (
	"github.com/gloo-foo/cli"
	command "github.com/gloo-foo/cmd-exec"
)

const synopsis = `exec [OPTION]... COMMAND [ARG]...

Run COMMAND with standard input, and write its output.`

// New returns the description of the program.
func New() cli.Program[command.Settings] {
	return cli.Program[command.Settings]{
		Name:     "exec",
		Summary:  "execute external commands",
		Synopsis: synopsis,
		Build:    build,
		Least:    1,
		Operands: cli.OperandsLast,
		Flags: []cli.Flag[command.Settings]{
			cli.Text[command.ExecWorkingDir]("directory", "C", "run COMMAND in DIRECTORY"),
			cli.List[command.ExecEnvVar]("env", "e", "set environment variable (NAME=VALUE)"),
			cli.Bool("use-shell", "s", "join the words and let sh read them", command.ExecUseShell),
			cli.Text[command.ExecShell]("shell", "", "join the words and let SHELL read them"),
			cli.Bool("ignore-errors", "", "succeed even if COMMAND exits non-zero", command.ExecIgnoreErrors),
			cli.Bool("quiet", "q", "discard COMMAND's standard error", command.ExecQuiet),
		},
	}
}

// build runs the operands as a command.
func build(inv cli.Invocation[command.Settings]) (cli.Source, cli.Command, error) {
	return inv.Stdin, command.Exec(inv.Operands, inv.Options...), nil
}
