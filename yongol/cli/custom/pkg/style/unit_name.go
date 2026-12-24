//ff:func feature=style type=util control=selection
//ff:what unitName — 단위 이름(단위 없는 0은 "no unit")
package style

// unitName names a length unit for a message.
func unitName(unit string) string {
	switch unit {
	case "":
		return "no unit"
	default:
		return unit
	}
}
