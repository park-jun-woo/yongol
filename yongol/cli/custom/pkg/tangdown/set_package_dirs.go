//ff:func feature=tangdown type=util control=iteration dimension=1
//ff:what Set.packageDirs — 파싱된 문서가 있는 디렉터리(TANGDOWN 패키지: services와 feature 폴더마다)를 처음 나온 순서로
package tangdown

import "path/filepath"

// packageDirs returns every directory holding a document of s that parsed,
// once each in path order: services itself (the resource documents' package)
// and each feature folder (one package per folder). A directory whose
// documents all failed to parse has nothing for the package check.
func (s *Set) packageDirs() []string {
	seen := map[string]bool{}
	var out []string
	for _, d := range s.Docs {
		dir := filepath.Dir(d.Path)
		if d.MountedDir != "" {
			dir = d.MountedDir
		}
		if d.AST != nil && !seen[dir] {
			seen[dir] = true
			out = append(out, dir)
		}
	}
	return out
}
