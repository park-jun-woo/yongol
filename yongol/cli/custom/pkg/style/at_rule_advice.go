//ff:func feature=style type=util control=selection
//ff:what atRuleAdvice — 부분집합 밖 at-rule마다 고치는 방법
package style

// atRuleAdvice says what to write instead of an at-rule outside the subset.
func atRuleAdvice(name string) string {
	switch name {
	case "@utility", "@apply":
		return "declare a component class in @layer components with one @apply of existing utilities"
	case "@keyframes":
		return "use the built-in animate-* utilities; custom keyframes are not in the subset"
	case "@media", "@container", "@supports", "@variant":
		return "use variants in @apply (md:, dark:, hover:) instead of conditional blocks"
	case "@tailwind":
		return `Tailwind v4 reads @import "tailwindcss" instead of @tailwind directives`
	case "@config", "@plugin":
		return "JavaScript configuration and plugins are not in the subset; declare tokens in @theme"
	default:
		return "the subset is @import, @theme, @layer components and @custom-variant dark"
	}
}
