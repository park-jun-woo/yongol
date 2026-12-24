//ff:func feature=openapi type=util control=iteration dimension=1
//ff:what leafError — 감싼 오류 사슬의 가장 안쪽 오류
package openapi

import "errors"

// leafError returns the innermost error of err's wrap chain.
func leafError(err error) error {
	for errors.Unwrap(err) != nil {
		err = errors.Unwrap(err)
	}
	return err
}
