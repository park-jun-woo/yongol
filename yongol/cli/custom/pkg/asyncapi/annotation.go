//ff:func feature=asyncapi type=util control=sequence
//ff:what annotation — 값을 제한하지 않는 스키마 키워드인가(설명, 예, 작성자의 x-*)
package asyncapi

import (
	"slices"
	"strings"
)

// allowedInError are the keywords, besides annotations, at the top of the
// payload of a refusal message.
var allowedInError = map[string]bool{"type": true, "required": true, "properties": true, "additionalProperties": true}

func annotation(key string) bool {
	return strings.HasPrefix(key, "x-") || slices.Contains([]string{"$comment", "title", "description", "examples", "deprecated", "externalDocs"}, key)
}
