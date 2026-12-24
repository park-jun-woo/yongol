//ff:func feature=opencli type=parser control=sequence
//ff:what ParseFile — 읽기·OpenCLI 표준 검증·용골 프로파일 검사
package opencli

import (
	"os"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func ParseFile(path string) (*Document, []diagnostic.Diagnostic) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, []diagnostic.Diagnostic{issue(path, CodeRead, err.Error())}
	}
	doc, err := decode(path, data)
	if err != nil {
		return nil, []diagnostic.Diagnostic{issue(path, CodeSpec, err.Error())}
	}
	if err := doc.checkCommands(); err != nil {
		return nil, []diagnostic.Diagnostic{issue(path, CodeCommand, err.Error())}
	}
	return doc, nil
}
