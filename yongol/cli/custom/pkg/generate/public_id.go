//ff:func feature=generate type=util control=sequence
//ff:what publicID — 보안 요구가 비었으면 operationId 하나, 아니면 없음
package generate

import "github.com/getkin/kin-openapi/openapi3"

// publicID returns []string{id} when the effective security sec is empty
// (the operation needs no token), else nil.
func publicID(id string, sec openapi3.SecurityRequirements) []string {
	if len(sec) > 0 {
		return nil
	}
	return []string{id}
}
