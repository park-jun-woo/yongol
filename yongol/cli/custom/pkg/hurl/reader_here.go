//ff:func feature=hurl type=parser control=sequence
//ff:what reader.here — 커서 위치
package hurl

import "github.com/tangine/tangstd/go/pkg/diagnostic"

// here is the position of the cursor.
func (r *reader) here() diagnostic.Pos {
	return r.posAt(r.idx)
}
