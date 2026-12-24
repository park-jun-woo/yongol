//ff:func feature=features type=parser control=selection
//ff:what movedPath — 파일 하나의 키 경로를 합친 Document의 경로로(feature 번호 밀기). 버린 테이블의 경로면 false
package features

import (
	"strings"
)

// movedPath maps a key path of one file to the merged Document:
// "features[i]..." becomes "features[i+feats]...", and a path under a
// dropped table ("tables.<key>...") is not kept. Other paths are kept.
func movedPath(path string, feats int, dups map[string]bool) (string, bool) {
	switch {
	case strings.HasPrefix(path, "features["):
		return shiftIndex(path, "features", feats), true
	case strings.HasPrefix(path, "tables."):
		key, _, _ := strings.Cut(strings.TrimPrefix(path, "tables."), ".")
		return path, !dups[key]
	default:
		return path, true
	}
}
