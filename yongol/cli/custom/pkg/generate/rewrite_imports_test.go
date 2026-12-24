//go:build ignore

// 지울 파일: 생성기가 TANGDOWN 패키지(디렉터리)마다 Go 패키지 하나를 tangdown GeneratePackage와 GenerateOptions.Imports로 만들게 되어 쓰지 않는다. 사용자 허가를 받아 저장소에서 뺀다.

//ff:func feature=generate type=test control=iteration dimension=1
//ff:what rewriteImports 시험 — 이름 붙은 import만 바꾸고, 파싱 안 되는 소스는 그대로
package generate

import (
	"strings"
	"testing"
)

func TestRewriteImports(t *testing.T) {
	src := "package p\n\nimport (\n\t계정 \"example.com/be/x\"\n\tseon \"example.com/be/x\"\n\t\"fmt\"\n)\n\nvar _ = fmt.Sprint(계정.A, seon.B)\n"
	got := rewriteImports(src, map[string]string{"계정": "m/internal/tangdown/users", "fmt": "nope"})
	for _, want := range []string{`계정 "m/internal/tangdown/users"`, `seon "example.com/be/x"`, `"fmt"`} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %s in\n%s", want, got)
		}
	}
	if got := rewriteImports("package", nil); got != "package" {
		t.Errorf("bad source: got %q, want it unchanged", got)
	}
}
