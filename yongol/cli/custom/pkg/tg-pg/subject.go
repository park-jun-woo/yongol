//ff:type feature=tgpg type=model
//ff:what subject — 자원 문서의 주제(테이블 이름)와 그 위치
package tgpg

import "github.com/tangine/tangstd/go/pkg/diagnostic"

// subject is the subject of one resource document: the table name it
// writes, and where the name stands.
type subject struct {
	Name string
	Pos  diagnostic.Pos
}
