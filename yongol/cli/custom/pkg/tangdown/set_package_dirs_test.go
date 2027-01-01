//ff:func feature=tangdown type=test control=sequence
//ff:what Set.packageDirs — 파싱된 문서가 있는 디렉터리를 한 번씩 경로 순으로(파싱 실패 문서만 있는 디렉터리는 빼고)
package tangdown

import (
	"path/filepath"
	"reflect"
	"testing"
)

func TestSetPackageDirs(t *testing.T) {
	ok := bindDoc(KindResource, "a")
	s := &Set{Docs: []*Document{
		{Path: "services/x/Op.md", Kind: KindFlow},
		{Path: "services/a.md", Kind: KindResource, AST: ok.AST},
		{Path: "services/b.md", Kind: KindResource, AST: ok.AST},
		{Path: "services/y/Op.md", Kind: KindFlow, AST: ok.AST},
	}}
	if got, want := s.packageDirs(), []string{"services", filepath.FromSlash("services/y")}; !reflect.DeepEqual(got, want) {
		t.Errorf("packageDirs = %v, want %v", got, want)
	}
	if got := (&Set{}).packageDirs(); got != nil {
		t.Errorf("empty set = %v", got)
	}
}
