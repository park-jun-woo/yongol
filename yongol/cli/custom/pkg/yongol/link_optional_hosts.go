//ff:func feature=orchestrator type=util control=iteration dimension=2
//ff:what linkOptionalHosts — 앱의 Go 호스트가 가져오는 선택 로컬 모듈(tangocr, tangspeech)을 로컬 체크아웃에 연결한다
package yongol

import (
	"strings"

	"github.com/tangine/tangcore/go/pkg/custom"
)

// linkOptionalHosts records the local checkout of each optional host module
// (OCR, speech) that p imports, so the generated go.mod replaces it. A Go
// host can import them without any direct TANGDOWN reference. A module whose
// checkout is missing is left to the go.mod require.
func (fs *Fullstack) linkOptionalHosts(p custom.Package) {
	for _, name := range []string{"tangocr", "tangspeech"} {
		module := "github.com/tangine/" + name + "/go"
		root := optionalHostDir(name)
		for _, imp := range p.Imports {
			if !strings.HasPrefix(imp.Path, module+"/") {
				continue
			}
			if root == "" {
				break
			}
			if fs.HostModules == nil {
				fs.HostModules = map[string]string{}
			}
			fs.HostModules[module] = root
			break
		}
	}
}
