//ff:func feature=generate type=test control=sequence
//ff:what isNotExist 시험 — 없음 오류만 참
package generate

import (
	"errors"
	"os"
	"testing"
)

func TestIsNotExist(t *testing.T) {
	_, err := os.Stat("/nonexistent/x")
	if !isNotExist(err) || isNotExist(errors.New("other")) || isNotExist(nil) {
		t.Fatal("isNotExist")
	}
}
