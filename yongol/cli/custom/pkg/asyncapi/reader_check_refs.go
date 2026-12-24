//ff:func feature=asyncapi type=rule control=iteration dimension=1
//ff:what reader.checkRefs — 클라이언트 선언의 문서 안 $ref가 모두 풀리는지 내려가며 본다(AAV-002)
package asyncapi

import (
	"fmt"
	"slices"
	"strings"

	"gopkg.in/yaml.v3"
)

// nameMaps are the keys whose object maps free names to objects, so that a
// key below them is never a keyword.
var nameMaps = []string{"servers", "channels", "operations", "messages", "schemas", "securitySchemes", "serverVariables", "variables", "parameters", "correlationIds", "replies", "replyAddresses", "messageTraits", "operationTraits", "properties", "patternProperties", "definitions", "dependencies"}

// dataKeys are the keys whose value is example or literal data, where $ref
// means nothing.
var dataKeys = []string{"examples", "default", "const", "enum"}

// checkRefs walks n and reports every reference into this document that has
// no target. names says that the keys of n are free names. References to
// other documents are left alone: yongol generates nothing from a client
// document.
func (r *reader) checkRefs(n *yaml.Node, names bool) {
	for _, item := range items(n) {
		r.checkRefs(item, false)
	}
	for _, e := range entries(n) {
		key := e.key.Value
		if !names && (slices.Contains(dataKeys, key) || strings.HasPrefix(key, "x-")) {
			continue
		}
		if ref := text(e.val); !names && key == "$ref" && strings.HasPrefix(ref, "#") && r.follow(n) == nil {
			r.report(CodeRef, e.val, fmt.Sprintf("$ref %q does not resolve in this document", ref), "")
			continue
		}
		r.checkRefs(e.val, !names && slices.Contains(nameMaps, key))
	}
}
