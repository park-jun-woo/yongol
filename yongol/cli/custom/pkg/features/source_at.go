//ff:func feature=features type=util control=iteration dimension=1
//ff:what Source.At — 키 경로의 위치. 적히지 않은 경로는 가장 가까운 조상 위치
package features

import "github.com/tangine/tangstd/go/pkg/diagnostic"

// At returns the position of path, or of its nearest written ancestor when
// path itself was not written (a missing key is reported at its parent).
// The document start is the last resort.
func (s *Source) At(path string) diagnostic.Pos {
	for p := path; p != ""; p = parentPath(p) {
		if pos, ok := s.Positions[p]; ok {
			return pos
		}
	}
	if pos, ok := s.Positions[""]; ok {
		return pos
	}
	return diagnostic.Pos{File: s.File, Line: 1, Col: 1}
}
