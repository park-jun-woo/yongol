//go:build ignore

// 지울 파일: 생성기가 TANGDOWN 패키지(디렉터리)마다 Go 패키지 하나를 tangdown GeneratePackage와 GenerateOptions.Imports로 만들게 되어 쓰지 않는다. 사용자 허가를 받아 저장소에서 뺀다.

//ff:func feature=generate type=generator control=iteration dimension=1
//ff:what rewriteImports — Go 소스에서 이름 붙은 import의 경로를 바꾼다(파싱 안 되면 그대로)
package generate

import (
	"bytes"
	"go/format"
	"go/parser"
	"go/token"
	"strconv"
)

// rewriteImports replaces the path of every import whose explicit name is
// a key of paths (import name → new path) and returns the formatted source.
// Source that does not parse (tangdown gen always formats its output, so it
// does) is returned as is for the Go compiler to report.
func rewriteImports(src string, paths map[string]string) string {
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "", src, parser.ParseComments)
	if err != nil {
		return src
	}
	for _, im := range f.Imports {
		if p, ok := importRename(im, paths); ok {
			im.Path.Value = strconv.Quote(p)
		}
	}
	var buf bytes.Buffer
	format.Node(&buf, fset, f)
	return buf.String()
}
