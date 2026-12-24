//ff:func feature=cli type=util control=selection
//ff:what unknownCommand — 알 수 없는 명령에 해당 범위의 사용법을 덧붙인다
package cli

import (
	"fmt"
	service "github.com/tangine/tangstd/go/pkg/errors"
	"strings"
)

func unknownCommand(s *ssot, name string) error {
	var help strings.Builder
	msg := fmt.Sprintf("unknown SSOT or command %q", name)
	if s == nil {
		printHelp(&help)
	} else {
		msg = fmt.Sprintf("yongl %s: unknown command %q", s.Name, name)
		printSSOTHelp(&help, s)
	}
	return service.New(0, "bad_request", usageErr(CodeUnknownCommand, msg).Error()+"\n\n"+strings.TrimSuffix(help.String(), "\n"))
}
