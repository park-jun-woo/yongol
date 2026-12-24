//ff:func feature=orchestrator type=test control=iteration dimension=1
//ff:what TestLinkOptionalHosts — 호스트가 가져오는 tangocr·tangspeech만 로컬 체크아웃에 연결하고 다른 모듈은 건드리지 않는다
package yongol

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/tangine/tangcore/go/pkg/custom"
)

func TestLinkOptionalHosts(t *testing.T) {
	for _, name := range []string{"tangocr", "tangspeech"} {
		module := "github.com/tangine/" + name + "/go"
		fs := &Fullstack{}
		fs.linkOptionalHosts(custom.Package{Imports: []custom.Import{{Path: "example.org/other"}, {Path: module + "x/pkg/a"}}})
		if len(fs.HostModules) != 0 {
			t.Fatalf("%s: linked without an import: %v", name, fs.HostModules)
		}
		fs.linkOptionalHosts(custom.Package{Imports: []custom.Import{{Path: module + "/pkg/a"}}})
		root := fs.HostModules[module]
		if root == "" {
			t.Logf("%s: no local checkout beside this repository", name)
			continue
		}
		if _, err := os.Stat(filepath.Join(root, "go.mod")); err != nil || len(fs.HostModules) != 1 {
			t.Fatalf("%s: %v %v", name, err, fs.HostModules)
		}
	}
}
