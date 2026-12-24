//ff:func feature=openapi type=parser control=iteration dimension=1
//ff:what flattenWrapped — 다중 오류를 감싼 오류를 항목마다 바깥 문구를 살린 contextError로 편다(아니면 그대로)
package openapi

import (
	"errors"
	"strings"
)

// flattenWrapped splits an error that wraps a multi-error ("invalid
// paths: a | b") into one error per item ("invalid paths: a", "invalid
// paths: b"), each a contextError over the item. An error that wraps
// nothing, wraps a single error, or whose text does not contain its
// cause's text (so the item's context cannot be rebuilt, e.g. "a Or b")
// is returned whole.
func flattenWrapped(err error) []error {
	inner := errors.Unwrap(err)
	parts := flattenErrors(inner)
	if len(parts) < 2 || !strings.Contains(err.Error(), inner.Error()) {
		return []error{err}
	}
	out := make([]error, 0, len(parts))
	for _, p := range parts {
		out = append(out, &contextError{msg: strings.Replace(err.Error(), inner.Error(), p.Error(), 1), err: p})
	}
	return out
}
