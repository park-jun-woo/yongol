//ff:func feature=hurl type=parser control=sequence
//ff:what reader.posAt — rune 색인의 위치
package hurl

import "github.com/tangine/tangstd/go/pkg/diagnostic"

// posAt is the position of rune index i.
func (r *reader) posAt(i int) diagnostic.Pos {
	return diagnostic.Pos{File: r.file, Line: r.line[i], Col: r.col[i]}
}
