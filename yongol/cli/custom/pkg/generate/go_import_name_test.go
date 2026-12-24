//go:build ignore

// 지울 파일: 생성기가 TANGDOWN 패키지(디렉터리)마다 Go 패키지 하나를 tangdown GeneratePackage와 GenerateOptions.Imports로 만들게 되어 쓰지 않는다. 사용자 허가를 받아 저장소에서 뺀다.

//ff:func feature=generate type=test control=iteration dimension=1
//ff:what goImportName 시험 — 보통 별칭, 키워드·미리 선언된 이름이면 +pkg
package generate

import "testing"

func TestGoImportName(t *testing.T) {
	for in, want := range map[string]string{"모델": "모델", "auth": "auth", "error": "errorpkg", "map": "mappkg", "len": "lenpkg"} {
		if got := goImportName(in); got != want {
			t.Errorf("goImportName(%q) = %q, want %q", in, got, want)
		}
	}
}
