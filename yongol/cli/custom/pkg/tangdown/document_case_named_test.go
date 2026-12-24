//go:build ignore

// 지울 파일: YGV-024 은퇴(403 거절을 권한 관문으로 묶지 않는다, 2026-12-05 사용자 승인 B9). 사용자 허가를 받아 저장소에서 뺀다.

//ff:func feature=tangdown type=test control=sequence
//ff:what Document.caseNamed — 같은 이름의 첫 사안(AST 안 포인터)을 찾고 없으면 false
package tangdown

import (
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"
)

func TestDocumentCaseNamed(t *testing.T) {
	d := bindDoc(KindFlow, "Run")
	d.AST.Cases = []ast.Case{{Name: "가", Line: 1}, {Name: "나", Line: 2}, {Name: "나", Line: 3}}
	c, ok := d.caseNamed("나")
	if !ok || c != &d.AST.Cases[1] {
		t.Errorf("caseNamed(나) = %+v, %v", c, ok)
	}
	if c, ok := d.caseNamed("다"); ok || c != nil {
		t.Errorf("caseNamed(다) = %+v, %v", c, ok)
	}
}
