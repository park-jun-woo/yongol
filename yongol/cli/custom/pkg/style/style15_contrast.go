//ff:func feature=style type=rule control=sequence
//ff:what CSL-004 — 컴포넌트의 배경·글자색 쌍을 토큰 값으로 풀어 WCAG AA 대비(4.5:1, 큰 글자 3:1) 미달을 알린다(lint)
package style

// style15Contrast: in every component, the text color on the background
// color meets WCAG 2.x AA (4.5:1, 3:1 for large text) in every variant
// context. Only pairs that resolve to opaque declared color tokens are
// judged.
func style15Contrast(set *Set) []finding {
	return withTheme(set, func(th theme) []finding {
		return componentsContrast(th, set.Shared.Components)
	})
}
