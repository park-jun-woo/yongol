//ff:func feature=asyncapi type=util control=iteration dimension=1
//ff:what closestBranch — 대안 가운데 작성자가 뜻했을 갈래의 잎. 어느 종류인지도 어긋나면 대안 오류 자체
package asyncapi

import "github.com/santhosh-tekuri/jsonschema/v6"

// closestBranch picks, among the failed branches of e, one that matches the
// value's kind (mismatched), then the one that failed deepest, then the one
// with the fewest failures. The $ref branch counts only when $ref is
// written. When no branch matches the kind, e itself is the answer.
func closestBranch(e *jsonschema.ValidationError, branches [][]*jsonschema.ValidationError) []*jsonschema.ValidationError {
	var best []*jsonschema.ValidationError
	candidates := 0
	for _, b := range branches {
		if missingRef(b) {
			continue
		}
		candidates++
		if best == nil || closer(e, b, best) {
			best = b
		}
	}
	if best == nil || candidates > 1 && mismatched(e, best) {
		return []*jsonschema.ValidationError{e}
	}
	return best
}
