//ff:type feature=tgpg type=model
//ff:what finding — 탐지 함수가 찾은 불일치 하나(위치, 메시지, 조언)
package tgpg

import "github.com/tangine/tangstd/go/pkg/diagnostic"

// finding is one mismatch a detector found.
type finding struct {
	Pos     diagnostic.Pos
	Message string
	Advice  string
}
