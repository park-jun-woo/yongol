//ff:type feature=hurl type=model
//ff:what TemplatePart — 템플릿 조각 하나(리터럴 글 또는 자리표시자)
package hurl

// TemplatePart is either literal text (Placeholder nil) or a placeholder.
type TemplatePart struct {
	Text        string
	Placeholder *Placeholder
}
