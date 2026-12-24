//ff:func feature=features type=parser control=iteration dimension=1
//ff:what mergePositions — 파일 하나의 위치 표를 합친 표로 옮긴다(feature 번호를 밀고, 버린 테이블과 이미 있는 키는 두고)
package features

import "github.com/tangine/tangstd/go/pkg/diagnostic"

// mergePositions copies the positions of one file into dst: feature paths
// shifted by feats (the number of features before the file), the paths of
// dropped tables skipped, and a path dst already has (the root, the
// "tables" and "features" keys of an earlier file) kept as it was.
func mergePositions(dst, src map[string]diagnostic.Pos, feats int, dups map[string]bool) {
	for path, pos := range src {
		moved, ok := movedPath(path, feats, dups)
		if _, had := dst[moved]; !ok || had {
			continue
		}
		dst[moved] = pos
	}
}
