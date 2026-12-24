//ff:func feature=oatg type=util control=selection
//ff:what shapeLabel — 메시지에 쓰는 값 꼴(리터럴, 형과 format)
package oatg

import "fmt"

// shapeLabel names the shape s in a message: "string literal \"x\"",
// "integer literal", "string (format date)" or "integer".
func shapeLabel(s shape) string {
	switch {
	case s.Literal:
		return fmt.Sprintf("string literal %q", s.Value)
	case s.Format != "":
		return fmt.Sprintf("%s (format %s)", s.Type, s.Format)
	default:
		return s.Type
	}
}
