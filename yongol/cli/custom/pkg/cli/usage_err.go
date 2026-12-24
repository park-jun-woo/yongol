//ff:func feature=cli type=util control=sequence
//ff:what usageErr — OpenCLI 사용법 오류의 진단과 해결 방법을 보존한다
package cli

import (
	"strings"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
	service "github.com/tangine/tangstd/go/pkg/errors"
)

func usageErr(code, msg string) error {
	var text strings.Builder
	printUsage(&text, []diagnostic.Diagnostic{usageDiag(code, msg)})
	return service.New(0, "bad_request", strings.TrimSuffix(text.String(), "\n"))
}
