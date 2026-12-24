//ff:func feature=external type=test control=iteration dimension=1
//ff:what packageName 시험 — 폴더 이름에서 소문자 글자·숫자, 숫자 시작·예약어·빈 이름은 오류
package external

import "testing"

func TestPackageName(t *testing.T) {
	for in, want := range map[string]string{"specs/internal/stripe": "stripe", "x/My-Api_2": "myapi2"} {
		if got, err := packageName(in); err != nil || got != want {
			t.Errorf("packageName(%q) = %q, %v; want %q", in, got, err, want)
		}
	}
	for _, in := range []string{"x/2pay", "x/type", "x/---"} {
		if got, err := packageName(in); err == nil {
			t.Errorf("packageName(%q) = %q, want error", in, got)
		}
	}
}
