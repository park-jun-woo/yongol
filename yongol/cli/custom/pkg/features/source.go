//ff:type feature=features type=model
//ff:what Source — 원문에서 각 키 경로가 적힌 위치(파일 이름과 경로 → 위치)
package features

import "github.com/tangine/tangstd/go/pkg/diagnostic"

// Source records where each key was written. It is not a declaration, so
// it never enters a hash. File is the catalog (the file, or the folder of
// a merged catalog); each position carries the file it is in.
//
// Positions is keyed by the dotted key path ("tables.posts.name",
// "features[0].ops[1].data.posts", "tables.posts.states[2]"); the position
// is that of the mapping key, or of the item for sequence items. The root
// path "" is the start of the document.
type Source struct {
	File      string
	Positions map[string]diagnostic.Pos
}
