//ff:func feature=style type=util control=sequence
//ff:what Sheet.pos — 바이트 오프셋을 file:line:col(열은 바이트, 1부터)로 바꾼다
package style

import (
	"sort"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// pos converts a byte offset of the sheet source to a position. Col counts
// bytes from the line start (diagnostic.Pos). tdewolff's parse.Position is
// not used: it counts runes and also breaks lines at \r and U+2028.
func (s *Sheet) pos(off int) diagnostic.Pos {
	line := sort.Search(len(s.lines), func(i int) bool { return s.lines[i] > off })
	return diagnostic.Pos{File: s.File, Line: line, Col: off - s.lines[line-1] + 1}
}
