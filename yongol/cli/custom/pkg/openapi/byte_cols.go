//ff:func feature=openapi type=util control=iteration dimension=1
//ff:what byteCols — 진단의 열(yaml·kin-openapi의 글자 단위)을 그 파일 원문으로 바이트 열로 바꾼다
package openapi

import "github.com/tangine/tangstd/go/pkg/diagnostic"

// byteCols converts the column of every diagnostic from the character
// count yaml.v3 and kin-openapi report to the byte column diagnostic.Pos
// documents, using the bytes of the diagnostic's own file in srcs (the
// root file, or an external $ref file the loader read). A file not in srcs
// keeps its column; an unknown column (0) stays 0.
func byteCols(srcs map[string][]byte, ds []diagnostic.Diagnostic) []diagnostic.Diagnostic {
	for i := range ds {
		ds[i].Col = diagnostic.ByteCol(srcs[ds[i].File], ds[i].Line, ds[i].Col)
	}
	return ds
}
