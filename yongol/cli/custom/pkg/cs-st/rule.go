//ff:type feature=csst type=model
//ff:what rule — 교차 규칙 하나(코드, 탐지 함수). 수준·요약·옛 ID·근거는 codes.yaml에
package csst

// rule is one Style ↔ STML cross rule: it reads only the app's sheet's
// component classes and the class="…" names of the STML sites. Each adapter
// supplies observations to a generated TANGDOWN case. The level follows the code.
// Summary, legacy names and basis are in codes.yaml.
type rule struct {
	ID       string
	Findings func(*input) []finding
}
