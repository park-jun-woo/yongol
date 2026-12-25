//ff:func feature=opencli type=parser control=selection
//ff:what Command.bind — x-tangdown 명시가 없으면 경로로 업무명을 정한다
package opencli

import (
	"fmt"
	"strings"

	"github.com/bcdxn/opencli/spec"
)

func (cmd *Command) bind(item map[string]any) error {
	if err := cmd.bindStdin(item); err != nil {
		return err
	}
	v, provided := item["x-tangdown"]
	if cmd.Kind == spec.CommandKindGroup {
		if provided {
			return fmt.Errorf("group %q cannot bind x-tangdown", cmd.CommandLine)
		}
		return nil
	}
	cmd.Kind = spec.CommandKindAction
	if provided {
		cmd.OperationID, _ = v.(string)
	} else {
		parts := strings.Fields(cmd.CommandLine)
		if len(parts) > 1 {
			parts = parts[1:]
		}
		for _, word := range strings.FieldsFunc(strings.Join(parts, " "), func(r rune) bool { return r == ' ' || r == '-' || r == '_' || r == '.' }) {
			cmd.OperationID += strings.ToUpper(word[:1]) + word[1:]
		}
	}
	if !operationID.MatchString(cmd.OperationID) {
		return fmt.Errorf("command %q needs a PascalCase x-tangdown", cmd.CommandLine)
	}
	return nil
}
