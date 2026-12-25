//ff:func feature=generate type=test control=iteration dimension=1
//ff:what TestMobileTargets — 플랫폼을 고르지 않음, 하나씩, 둘 다인 경우마다 고른 모듈만 생성되는지 확인한다
package generate

import "testing"

func TestMobileTargets(t *testing.T) {
	plain := mobileTree(t, "", nil)
	if len(plain) == 0 {
		t.Fatal("the project without mobile generated nothing to compare")
	}
	for _, targets := range []string{"", "android", "ios", "android, ios"} {
		t.Run("["+targets+"]", func(t *testing.T) { expectMobileTargets(t, targets, plain) })
	}
}
