//ff:type feature=openapi type=model
//ff:what specKey — 같은 곳의 같은 검증 오류를 한 번만 내기 위한 열쇠(위치, 가장 안쪽 오류 문구)
package openapi

import "github.com/tangine/tangstd/go/pkg/diagnostic"

// specKey identifies one validation problem: kin-openapi validates a
// $ref'd schema at its declaration and again at every use, so the same
// innermost error at the same position comes back once per path.
type specKey struct {
	pos  diagnostic.Pos
	leaf string
}
