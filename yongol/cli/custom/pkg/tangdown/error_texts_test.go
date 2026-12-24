//go:build ignore

// 지울 파일: tangdown 오류 문자열("path:line: message")을 자르지 않고 diag.FromError로 코드·줄·열을 받는다(2026-12-05 TANGDOWN 패키지 이행). 사용자 허가를 받아 저장소에서 뺀다.

//ff:func feature=tangdown type=test control=sequence
//ff:what errorTexts — errors.Join 묶음을 재귀로 펴고 여러 줄 오류는 줄마다 나누며 빈 줄은 버린다
package tangdown

import (
	"errors"
	"reflect"
	"testing"
)

func TestErrorTexts(t *testing.T) {
	inner := errors.Join(errors.New("c"), errors.New("d\n"))
	got := errorTexts(errors.Join(errors.New("a\n\n  \nb"), inner))
	if want := []string{"a", "b", "c", "d"}; !reflect.DeepEqual(got, want) {
		t.Errorf("errorTexts = %q, want %q", got, want)
	}
	if got := errorTexts(errors.New("one")); !reflect.DeepEqual(got, []string{"one"}) {
		t.Errorf("single = %q", got)
	}
	if got := errorTexts(errors.New("\n")); got != nil {
		t.Errorf("blank = %q, want nil", got)
	}
}
