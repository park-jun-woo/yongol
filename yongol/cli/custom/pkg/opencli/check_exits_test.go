//ff:func feature=opencli type=test control=iteration dimension=1
//ff:what checkExits — 성공과 실패의 경계값 및 종료 상태 중복 판정 검증
package opencli

import (
	"testing"

	"github.com/bcdxn/opencli/spec"
)

func TestCheckExits(t *testing.T) {
	for _, tc := range []struct {
		exit    spec.ExitCode
		allowed bool
	}{
		{spec.ExitCode{Status: "OK", Code: 0}, true},
		{spec.ExitCode{Status: "OK", Code: 1}, false},
		{spec.ExitCode{Status: "FAIL", Code: -1}, false},
		{spec.ExitCode{Status: "FAIL", Code: 0}, false},
		{spec.ExitCode{Status: "FAIL", Code: 1}, true},
		{spec.ExitCode{Status: "FAIL", Code: 255}, true},
		{spec.ExitCode{Status: "FAIL", Code: 256}, false},
	} {
		if err := checkExits([]spec.ExitCode{tc.exit}); (err == nil) != tc.allowed {
			t.Errorf("%+v: %v", tc.exit, err)
		}
	}
	if err := checkExits([]spec.ExitCode{{Status: "FAIL", Code: 1}, {Status: "FAIL", Code: 2}}); err == nil {
		t.Error("duplicate status accepted")
	}
}
