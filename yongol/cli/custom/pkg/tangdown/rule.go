//ff:type feature=tangdown type=model
//ff:what rule — 프로파일 단독 규칙 하나(코드, 탐지 함수)
package tangdown

// rule is one single-document profile rule. Its level comes from the
// kind letter of its code; its summary and explain text from codes.yaml.
type rule struct {
	ID     string
	Detect func(d *Document) []finding
}
