//ff:type feature=style type=model
//ff:what finding — 탐지 함수가 찾은 위반 하나(위치, 메시지, 조언)
package style

import "github.com/tangine/tangstd/go/pkg/diagnostic"

// finding is one violation a detector found.
type finding struct {
	Pos     diagnostic.Pos
	Message string
	Advice  string
}
