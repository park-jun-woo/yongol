//ff:type feature=ftmf type=model
//ff:what rule — 교차 규칙 하나(코드, 탐지 함수). 수준·요약·옛 ID·근거는 codes.yaml에
package ftmf

// rule is one Features ↔ Manifest cross rule: it reads only the features
// catalogs of the apps and the manifest. Every rule is judged in plain Go.
// Its level comes from the code's kind letter; its summary, legacy names
// and basis are in codes.yaml.
type rule struct {
	ID     string
	Detect func(*input) []finding
}
