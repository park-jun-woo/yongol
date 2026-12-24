//ff:func feature=asyncapi type=util control=iteration dimension=1
//ff:what literalCheck.resolve — 스키마의 $ref를 따라간 객체. 불리언 스키마나 없는 스키마면 nil
package asyncapi

import "strings"

// resolve follows the $refs reader.bundle wrote. A schema that only refers
// back to itself was reported before (AAV-002), so this ends.
func (c *literalCheck) resolve(schema any) map[string]any {
	s, _ := schema.(map[string]any)
	for {
		ref, ok := s["$ref"].(string)
		if !ok {
			return s
		}
		s, _ = c.definitions[strings.TrimPrefix(ref, "#/definitions/")].(map[string]any)
	}
}
