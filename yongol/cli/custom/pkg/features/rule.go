//ff:type feature=features type=model
//ff:what rule — 단독 규칙 하나(코드 상수, 탐지 함수). 수준·요약은 코드와 codes.yaml에서
package features

// rule is one single-file check rule. Findings supplies observations to its generated TANGDOWN case.
type rule struct {
	ID       string // generated code constant (codes_gen.go)
	Findings func(*Document) []finding
}
