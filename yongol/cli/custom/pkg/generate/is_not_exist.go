//ff:func feature=generate type=util control=sequence
//ff:what isNotExist — 오류가 "없음"이면 참
package generate

import (
	"errors"
	"io/fs"
)

// isNotExist reports whether err says a file does not exist.
func isNotExist(err error) bool {
	return errors.Is(err, fs.ErrNotExist)
}
