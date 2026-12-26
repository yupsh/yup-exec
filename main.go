// Command yup-exec runs a command.
package main

import (
	"github.com/gloo-foo/cli"
	command "github.com/gloo-foo/cmd-exec"
)

// version is the version of the program. The release sets it with the linker flag
// -X main.version.
var version = "dev"

const synopsis = `exec [OPTION]... COMMAND [ARG]...

Run COMMAND with standard input, and write its output.`

func program() cli.Program[command.Settings] {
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
	return cli.Lines(inv.Stdin), command.Exec(inv.Operands, inv.Options...), nil
}

func main() { cli.Main(program(), version, cli.ThisProcess()) }
