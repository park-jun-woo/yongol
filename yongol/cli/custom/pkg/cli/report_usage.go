//ff:func feature=cli type=util control=selection
//ff:what ReportUsage — OpenCLI의 호출 오류에 명령별 안내와 YGC 진단을 붙인다
package cli

import (
	"fmt"
	"github.com/tangine/tangine/go/pkg/tangine"
	"strings"
)

func ReportUsage(ctx tangine.Context, b tangine.Backing) error {
	p, err := tangine.Arg[map[string]any](ctx, b, "problem")
	if err != nil {
		return err
	}
	path, _ := p["command"].(string)
	msg, _ := p["message"].(string)
	args, _ := p["args"].([]string)
	parts := strings.Fields(path)
	var scope *ssot
	if len(parts) > 1 {
		scope = findSSOT(parts[1])
	}
	if len(args) > 0 && p["group"] == true {
		return unknownCommand(scope, args[0])
	}
	if len(args) > 0 {
		msg = fmt.Sprintf("unexpected arguments %q", args)
	}
	if p["flag"] == true {
		hint := "yongl help"
		if scope != nil {
			hint = "yongl " + scope.Name + " help"
		}
		msg += " (" + hint + ")"
	}
	return usageErr(CodeArguments, path+": "+msg)
}
