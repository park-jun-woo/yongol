//ff:type feature=oatg type=model
//ff:what rule — 교차 규칙 하나(코드, 탐지 함수). 수준·요약·옛 ID·근거는 codes.yaml에
package oatg

// rule is one OpenAPI ↔ TANGDOWN cross rule: it reads only the OpenAPI
// documents and the parsed TANGDOWN documents. TANGDOWN evaluates the observations. Its
// level comes from the code's kind letter; its summary, legacy names and
// basis are in codes.yaml.
type rule struct {
	ID       string
	Findings func(*input) []finding
}
