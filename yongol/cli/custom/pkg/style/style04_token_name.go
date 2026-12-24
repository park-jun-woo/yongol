//ff:func feature=style type=rule control=iteration dimension=2
//ff:what CSV-002 — 토큰 이름이 Tailwind v4 테마 네임스페이스·키·하위 속성 규칙에 맞는가
package style

// style04TokenName: every token name is in a Tailwind v4 theme namespace
// with a lowercase kebab-case key and a sub-property Tailwind reads. A
// variable in no namespace makes no utility, so @apply cannot use it.
func style04TokenName(set *Set) []finding {
	var out []finding
	for _, s := range sheets(set) {
		for _, t := range s.Tokens {
			if msg := tokenNameProblem(t); msg != "" {
				out = append(out, finding{Pos: t.Pos, Message: msg, Advice: "theme namespaces: color, font, text, font-weight, tracking, leading, tab-size, breakpoint, container, spacing, radius, shadow, inset-shadow, drop-shadow, text-shadow, blur, perspective, zoom, aspect, ease, animate (tailwindcss.com/docs/theme)"})
			}
		}
	}
	return out
}
