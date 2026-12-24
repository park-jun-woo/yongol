//ff:type feature=oapg type=model
//ff:what entityResponse — 엔티티 하나를 돌려주는 operation 성공 응답 하나(엔티티 이름, 모양 글자, 인라인인지)
package oapg

// entityResponse is the success response of one operation that returns
// entity Entity (a components.schemas name naming a DDL table). Shape
// tells representations apart: "$ref Name" or "inline {k1, k2, ...}".
type entityResponse struct {
	Op     operation
	Entity string
	Shape  string
	Inline bool
}
