//ff:func feature=openapi type=parser control=selection
//ff:what flattenErrors — kin-openapi MultiError·errors.Join·다중 오류를 감싼 오류를 (중첩 포함) 낱개 오류 목록으로 편다
package openapi

import (
	"errors"

	"github.com/getkin/kin-openapi/openapi3"
)

// flattenErrors returns the single errors inside err, nil for nil. A
// MultiError and an errors.Join (Unwrap() []error whose text is the items'
// texts joined) are split into their items, recursively. Another error
// with several causes (fmt.Errorf with two %w) says more than its items,
// so it stays whole. A wrapper around a multi-error is split by
// flattenWrapped, each item keeping the wrapper's text.
func flattenErrors(err error) []error {
	switch e := err.(type) {
	case nil:
		return nil
	case openapi3.MultiError:
		return flattenAll(e)
	case interface{ Unwrap() []error }:
		if j := errors.Join(e.Unwrap()...); j != nil && j.Error() == err.Error() {
			return flattenAll(e.Unwrap())
		}
		return []error{err}
	default:
		return flattenWrapped(err)
	}
}
