//go:build ignore

// 지울 파일: 생성기가 TANGDOWN 패키지(디렉터리)마다 Go 패키지 하나를 tangdown GeneratePackage와 GenerateOptions.Imports로 만들게 되어 쓰지 않는다. 사용자 허가를 받아 저장소에서 뺀다.

//ff:func feature=generate type=test control=sequence
//ff:what importRename 시험 — 이름 없는 import, 모르는 이름, 아는 이름
package generate

import (
	"go/ast"
	"testing"
)

func TestImportRename(t *testing.T) {
	paths := map[string]string{"모델": "m/internal/model"}
	if _, ok := importRename(&ast.ImportSpec{}, paths); ok {
		t.Error("unnamed import: want no rename")
	}
	if _, ok := importRename(&ast.ImportSpec{Name: ast.NewIdent("x")}, paths); ok {
		t.Error("unknown name: want no rename")
	}
	if p, ok := importRename(&ast.ImportSpec{Name: ast.NewIdent("모델")}, paths); !ok || p != "m/internal/model" {
		t.Errorf("got %q, %v", p, ok)
	}
}
