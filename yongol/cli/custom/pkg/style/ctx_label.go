//ff:func feature=style type=util control=selection
//ff:what ctxLabel — 변형 맥락 표시(" [dark:hover]"), 바탕 맥락이면 ""
package style

// ctxLabel shows a variant context in a message; "" for the base context.
func ctxLabel(ctx string) string {
	switch ctx {
	case "":
		return ""
	default:
		return " [" + ctx + "]"
	}
}
