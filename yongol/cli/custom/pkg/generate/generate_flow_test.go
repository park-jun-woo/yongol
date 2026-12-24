//go:build ignore

// 지울 파일: 생성기가 TANGDOWN 패키지(디렉터리)마다 Go 패키지 하나를 tangdown GeneratePackage와 GenerateOptions.Imports로 만들게 되어 쓰지 않는다. 사용자 허가를 받아 저장소에서 뺀다.

//ff:func feature=generate type=test control=iteration dimension=1
//ff:what generateFlow 시험 — 문서별 패키지에 쓰고 참조 import를 바꾼다; 파싱 안 된 문서, go.mod 없음, 폴더·파일 못 씀
package generate

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/park-jun-woo/yongol/pkg/tangdown"
)

func TestGenerateFlow(t *testing.T) {
	_, set := tangdownSpecs(t, nil)
	var getMe *tangdown.Document
	for _, d := range set.Docs {
		if strings.HasSuffix(d.Path, "GetMe.md") {
			getMe = d
		}
	}
	backend := writeTree(t, map[string]string{"go.mod": "module example.com/be\n\ngo 1.25.0\n"})
	src, err := generateFlow(getMe, "account/GetMe.md", backend, "example.com/be")
	if err != nil {
		t.Fatal(err)
	}
	written, _ := os.ReadFile(filepath.Join(backend, "internal", "tangdown", "account", "GetMe", "GetMe.go"))
	for _, want := range []string{"package GetMe", `계정 "example.com/be/internal/tangdown/users"`, `모델 "example.com/be/internal/model"`, `errorpkg "github.com/tangine/tangstd/go/pkg/errors"`} {
		if !strings.Contains(src, want) || !strings.Contains(string(written), want) {
			t.Errorf("missing %s in\n%s", want, src)
		}
	}
	if _, err := generateFlow(&tangdown.Document{}, "x.md", backend, "m"); err == nil {
		t.Error("unparsed document: want an error")
	}
	if _, err := generateFlow(getMe, "account/GetMe.md", t.TempDir(), "m"); err == nil {
		t.Error("no go.mod above the backend: want an error")
	}
	blocked := writeTree(t, map[string]string{"go.mod": "module m\n", "internal/tangdown/account": "x"})
	if _, err := generateFlow(getMe, "account/GetMe.md", blocked, "m"); err == nil {
		t.Error("package folder under a file: want an error")
	}
	taken := writeTree(t, map[string]string{"go.mod": "module m\n", "internal/tangdown/account/GetMe/GetMe.go/x": "x"})
	if _, err := generateFlow(getMe, "account/GetMe.md", taken, "m"); err == nil {
		t.Error("file is a folder: want an error")
	}
}
