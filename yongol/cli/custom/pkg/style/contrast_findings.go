//ff:func feature=style type=rule control=iteration dimension=1
//ff:what contrastFindings — 컴포넌트 하나의 변형 맥락마다 배경·글자색 대비를 잰다
package style

// contrastFindings judges every variant context ("", "hover", "dark",
// "dark:hover", ...) that has a bg-* or text-* color utility.
func contrastFindings(th theme, c Component) []finding {
	colors := tokenValues(th.Tokens, "color")
	bg := prefixed(c, "bg-", colors)
	fg := prefixed(c, "text-", colors)
	var out []finding
	for _, ctx := range contexts(bg, fg) {
		if f, ok := pairFinding(th, c, ctx, bg, fg); ok {
			out = append(out, f)
		}
	}
	return out
}
