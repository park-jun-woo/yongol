//go:build ignore

// 지울 파일: 생성기가 TANGDOWN 패키지(디렉터리)마다 Go 패키지 하나를 tangdown GeneratePackage와 GenerateOptions.Imports로 만들게 되어 쓰지 않는다. 사용자 허가를 받아 저장소에서 뺀다.

//ff:func feature=generate type=util control=sequence
//ff:what importRename — import 하나의 새 경로(이름이 paths에 있으면)
package generate

import "go/ast"

// importRename returns the new path of im when it has an explicit name that
// paths maps.
func importRename(im *ast.ImportSpec, paths map[string]string) (string, bool) {
	if im.Name == nil {
		return "", false
	}
	p, ok := paths[im.Name.Name]
	return p, ok
}
