//ff:func feature=huoa type=util control=iteration dimension=1
//ff:what newInput — Hurl 파일과 app OpenAPI 문서를 규칙 입력으로 펼친다(요청마다 경로를 한 번 맞춘다)
package huoa

import (
	"github.com/park-jun-woo/yongol/pkg/hurl"
	"github.com/park-jun-woo/yongol/pkg/openapi"
)

// newInput flattens files and apis into the rule input, matching every
// {{host}} request to its operation once.
func newInput(files []hurl.File, apis map[string]*openapi.Document) *input {
	in := &input{Operations: operations(apis)}
	for _, f := range files {
		in.Paths = append(in.Paths, f.Path)
		in.Smoke = in.Smoke || isSmoke(f.Path)
		in.Calls = append(in.Calls, fileCalls(f, in.Operations)...)
	}
	return in
}
