//ff:func feature=tangdown type=rule control=iteration dimension=2
//ff:what Set.packageDiags — services와 feature 폴더마다 tangdown 패키지 검사(registry.DiagnosePackageWith, 호스트 키)를 돌려 TGV/TGL-NNN 진단을 그대로 옮긴다
package tangdown

import (
	"github.com/tangine/tangcore/go/pkg/tangeul/registry"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// packageDiags runs tangdown's package check (registry.DiagnosePackageWith,
// told the keys the bridge puts in, hostContextKeys, for TGV-041) once
// per directory holding a parsed document (packageDirs): services, the
// package of the resource documents, and every feature folder, each one
// TANGDOWN package that reads the packages its references reach (a flow
// document's ".." is services). Its TGV-NNN errors and TGL-NNN warnings
// pass with tangdown's code and message (packageDiag). This is the only run
// of tangdown's checks: each directory once, and a package check reports only
// the documents of its own directory, so no diagnostic comes twice.
func (s *Set) packageDiags() []diagnostic.Diagnostic {
	docs := s.docsByPath()
	files := s.packageFiles()
	var out []diagnostic.Diagnostic
	for _, dir := range s.packageDirs() {
		for _, x := range registry.DiagnosePackageWith(dir, registry.PackageOptions{HostKeys: hostContextKeys, Files: files}) {
			if c, ok := packageDiag(x, docs); ok {
				out = append(out, c)
			}
		}
	}
	return out
}
