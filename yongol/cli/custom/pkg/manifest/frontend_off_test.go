//ff:func feature=manifest type=test control=sequence
//ff:what frontendOff — enabled: false로 적었을 때만 참(블록 없음·enabled 없음·true는 거짓)
package manifest

import "testing"

func TestFrontendOff(t *testing.T) {
	off, on := false, true
	if frontendOff(nil) || frontendOff(&Frontend{}) || frontendOff(&Frontend{Enabled: &on}) || !frontendOff(&Frontend{Enabled: &off}) {
		t.Error("frontendOff must be true only for enabled: false")
	}
}
