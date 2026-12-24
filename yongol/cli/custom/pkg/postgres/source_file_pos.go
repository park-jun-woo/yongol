//ff:func feature=postgres type=util control=sequence
//ff:what sourceFile.pos — 바이트 오프셋을 file:line:col 위치로 바꾼다
package postgres

import (
	"sort"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// pos converts a byte offset into a 1-based line and byte column.
func (f *sourceFile) pos(offset int) diagnostic.Pos {
	line := sort.Search(len(f.lineStarts), func(i int) bool { return f.lineStarts[i] > offset })
	return diagnostic.Pos{File: f.path, Line: line, Col: offset - f.lineStarts[line-1] + 1}
}
