//ff:type feature=style type=model
//ff:what rule — 단독 규칙 하나(코드 상수, 탐지 함수). 요약·옛 코드는 codes.yaml, 수준은 코드 글자에서
package style

// rule is one single-SSOT check rule: it reads only the style sheets.
// Every rule is judged in plain Go (RULES.md "경로"). Its summary and
// legacy code are in codes.yaml; its level follows the kind letter of ID
// (diagnostic.CodeLevel).
type rule struct {
	ID     string
	Detect func(*Set) []finding
}
