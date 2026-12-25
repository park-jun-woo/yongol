//ff:func feature=generate type=test-helper control=sequence
//ff:what expectMobileTargets — 고른 플랫폼의 모듈만 arts/<플랫폼>/phone에 생기고, 모바일이 없는 app은 나오지 않으며, 나머지 산출물은 mobile 블록이 없을 때(plain)와 같은지 본다
package generate

import (
	"maps"
	"strings"
	"testing"
)

func expectMobileTargets(t *testing.T, targets string, plain map[string]string) {
	t.Helper()
	got := mobileTree(t, targets, mobileCustomFiles)
	android, ios := mobileBelow(got, "android/phone/"), mobileBelow(got, "ios/phone/")
	if (len(android) > 0) != strings.Contains(targets, "android") || (len(ios) > 0) != strings.Contains(targets, "ios") {
		t.Errorf("android/phone has %d files, ios/phone has %d", len(android), len(ios))
	}
	if len(android) != len(mobileBelow(got, "android/")) || len(ios) != len(mobileBelow(got, "ios/")) {
		t.Error("a module of an app without mobile was generated")
	}
	maps.DeleteFunc(got, func(path, _ string) bool {
		return strings.HasPrefix(path, "android/") || strings.HasPrefix(path, "ios/")
	})
	if !maps.Equal(got, plain) {
		t.Errorf("the other artifacts changed: %v, want %v", got, plain)
	}
}
