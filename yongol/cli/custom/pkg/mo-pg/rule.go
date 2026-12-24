//ff:type feature=mopg type=model
//ff:what rule — 교차 규칙 하나(코드, 탐지 함수). 수준·요약·옛 ID·근거는 codes.yaml에
package mopg

// rule is one Models ↔ DDL cross rule: it reads only the model queries
// and the DDL tables of each database. TANGDOWN evaluates the observations.
// Its level comes from the code's kind letter; its summary, legacy names
// and basis are in codes.yaml.
type rule struct {
	ID       string
	Findings func(*input) []finding
}
