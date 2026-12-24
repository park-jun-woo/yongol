//ff:type feature=postgres type=model
//ff:what nameHeader — 문장 하나의 name 주석을 읽은 결과(찾았는지, 쓸 수 있는지, 이름·결과 종류·위치)
package postgres

import "github.com/park-jun-woo/yongol/pkg/schema"

// nameHeader is the outcome of reading a statement's name comment. found
// is true once sqlc would have taken a comment as the name (valid or
// not); ok is true when it was valid.
type nameHeader struct {
	seen      bool // some name comment was looked at, used or not
	found, ok bool
	name      string
	cmd       schema.QueryCmd
	offset    int
}
