//ff:func feature=style type=util control=sequence
//ff:what before — 위치 a가 b보다 앞인가(같은 파일 안 줄·열)
package style

import "github.com/tangine/tangstd/go/pkg/diagnostic"

// before reports whether a comes before b in the same file.
func before(a, b diagnostic.Pos) bool {
	return a.Line < b.Line || a.Line == b.Line && a.Col < b.Col
}
