//ff:func feature=opencli type=parser control=sequence
//ff:what Command.bindStdin — x-yongol-stdin이 가리키는 유일한 필수 문자열 인자를 표준 입력으로 받게 한다
package opencli

import (
	"fmt"

	"github.com/bcdxn/opencli/spec"
)

// bindStdin reads x-yongol-stdin: the name of the only argument of an action,
// a required string, which the generated command takes from standard input.
// The choice is kept in ArgsModifiers, the words the official model shows for
// the arguments in a usage line: "<stdin>" in place of its "<arguments>".
func (cmd *Command) bindStdin(item map[string]any) error {
	v, provided := item["x-yongol-stdin"]
	if !provided {
		return nil
	}
	if cmd.Kind == spec.CommandKindGroup {
		return fmt.Errorf("group %q cannot use x-yongol-stdin", cmd.CommandLine)
	}
	name, _ := v.(string)
	if name == "" || len(cmd.Args) != 1 || cmd.Args[0].Name != name {
		return fmt.Errorf("command %q: x-yongol-stdin must name the only argument of the command", cmd.CommandLine)
	}
	arg := cmd.Args[0]
	if !arg.Required || arg.Type != "string" || arg.Variadic || arg.Passthrough {
		return fmt.Errorf("command %q: x-yongol-stdin needs argument %q to be one required string, neither variadic nor passthrough", cmd.CommandLine, name)
	}
	cmd.ArgsModifiers = []string{"<stdin>"}
	return nil
}
