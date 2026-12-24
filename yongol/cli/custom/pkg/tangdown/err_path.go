//ff:func feature=tangdown type=util control=sequence
//ff:what errPath — 파일 시스템 오류가 가리키는 경로(*fs.PathError가 아니면 대신 쓸 경로)
package tangdown

import (
	"errors"
	"io/fs"
)

// errPath returns the path err is about: the Path of an *fs.PathError in
// its chain, else fallback.
func errPath(err error, fallback string) string {
	var pe *fs.PathError
	if errors.As(err, &pe) {
		return pe.Path
	}
	return fallback
}
