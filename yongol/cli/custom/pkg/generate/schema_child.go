//ff:func feature=generate type=util control=selection
//ff:what schemaChild — 명세 키워드 아래로 스키마를 찾으러 내려갈지, 그 아래 키가 작성자가 지은 이름인지 준다
package generate

import "strings"

// schemaChild tells how to look for schemas below the keyword key: data
// is true for a value that is data, not schemas, and names for a mapping
// whose keys are names the author chose, not keywords.
func schemaChild(key string) (data, names bool) {
	switch key {
	case "example", "examples", "default", "const", "enum", "links":
		return true, false
	case "properties", "patternProperties", "$defs", "definitions", "dependentSchemas",
		"schemas", "responses", "parameters", "headers", "requestBodies", "callbacks",
		"webhooks", "pathItems", "encoding":
		return false, true
	default:
		return strings.HasPrefix(key, "x-"), false
	}
}
