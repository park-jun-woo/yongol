//ff:func feature=tangdown type=test control=sequence
//ff:what errPath 시험 — 사슬 안 *fs.PathError의 경로, 없으면 대신 쓸 경로
package tangdown

import (
	"errors"
	"fmt"
	"io/fs"
	"testing"
)

func TestErrPath(t *testing.T) {
	pe := &fs.PathError{Op: "open", Path: "/s/services/zz", Err: fs.ErrPermission}
	if got := errPath(fmt.Errorf("walk: %w", pe), "/s"); got != "/s/services/zz" {
		t.Errorf("wrapped PathError = %q", got)
	}
	if got := errPath(errors.New("other"), "/s"); got != "/s" {
		t.Errorf("plain error = %q", got)
	}
}
