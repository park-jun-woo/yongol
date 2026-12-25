//ff:func feature=generate type=accessor control=iteration dimension=1
//ff:what cliData.Stdin — 표준 입력으로 인자를 받는 명령(x-yongol-stdin)이 있는지
package generate

import "slices"

// Stdin reports whether a command of the app takes its argument from standard
// input: only then does the entry point carry the reader. opencli.ParseFile
// marks such a command with "<stdin>" in ArgsModifiers.
func (d cliData) Stdin() bool {
	for _, command := range d.Document.Commands {
		if slices.Contains(command.ArgsModifiers, "<stdin>") {
			return true
		}
	}
	return false
}
