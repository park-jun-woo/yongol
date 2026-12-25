//ff:func feature=generate type=test-helper control=sequence
//ff:what expectMobileChange — 계약 src의 old를 new로 바꿔 생성하면 두 플랫폼의 모듈이 모두 base와 달라지는지 본다
package generate

import (
	"maps"
	"strings"
	"testing"
)

func expectMobileChange(t *testing.T, base map[string]string, file, src, old, new string) {
	t.Helper()
	if !strings.Contains(src, old) {
		t.Fatalf("the contract has no %q", old)
	}
	got := mobileTree(t, "android, ios", map[string]string{file: strings.Replace(src, old, new, 1)})
	if maps.Equal(mobileBelow(got, "android/phone/"), mobileBelow(base, "android/phone/")) {
		t.Error("android: the change is not in the generated module")
	}
	if maps.Equal(mobileBelow(got, "ios/phone/"), mobileBelow(base, "ios/phone/")) {
		t.Error("ios: the change is not in the generated module")
	}
}
