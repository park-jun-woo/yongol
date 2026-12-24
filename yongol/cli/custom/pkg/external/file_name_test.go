//ff:func feature=external type=test control=iteration dimension=1
//ff:what fileName 시험 — snake_case 파일 이름, 끝 낱말이 test·GOOS·GOARCH면 _op
package external

import "testing"

func TestFileName(t *testing.T) {
	for in, want := range map[string]string{
		"GetStatus": "get_status.go", "RunTest": "run_test_op.go", "BuildLinux": "build_linux_op.go",
		"GetArm64": "get_arm64_op.go", "Test": "test.go", "Hold": "hold.go",
	} {
		if got := fileName(in); got != want {
			t.Errorf("fileName(%q) = %q, want %q", in, got, want)
		}
	}
}
