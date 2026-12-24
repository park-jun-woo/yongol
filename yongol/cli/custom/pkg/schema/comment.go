//ff:type feature=schema type=model
//ff:what Comment — 원문 주석 하나(표시 포함 원문과 위치)
package schema

import "github.com/tangine/tangstd/go/pkg/diagnostic"

// Comment is one source comment, markers ("--", "/* */") included.
type Comment struct {
	Text string
	Pos  diagnostic.Pos
}
