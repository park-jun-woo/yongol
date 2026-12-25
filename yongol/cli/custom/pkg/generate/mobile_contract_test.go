//ff:func feature=generate type=test control=iteration dimension=1
//ff:what TestMobileContract — 두 플랫폼의 생성물에 앱 식별자·기준 주소와 HTTPS·WSS 계약의 오퍼레이션·경로·파라미터·미디어 타입이 들어가고 평문 주소와 다른 app의 계약은 없는지 확인한다
package generate

import (
	"maps"
	"slices"
	"strings"
	"testing"
)

// The names and the layout of the generated code are each platform's own, so
// operation names are looked for without regard to case.
func TestMobileContract(t *testing.T) {
	got := mobileTree(t, "android, ios", nil)
	for _, platform := range []string{"android", "ios"} {
		all := strings.Join(slices.Sorted(maps.Values(mobileBelow(got, platform+"/phone/"))), "\n")
		lower := strings.ToLower(all)
		missing := func(want string) bool { return !strings.Contains(all, want) }
		if lost := slices.DeleteFunc([]string{"com.example.phone", "https://gateway.example", "/phone/status", "/phone/photo", "/phone/live", "note_id", "draft_only", "application/json", "application/octet-stream"}, func(s string) bool { return !missing(s) }); len(lost) > 0 {
			t.Errorf("%s: no %q", platform, lost)
		}
		if lost := slices.DeleteFunc([]string{"readstatus", "savenote", "readphoto", "askroom", "leaveroom", "roomnews"}, func(s string) bool { return strings.Contains(lower, s) }); len(lost) > 0 {
			t.Errorf("%s: no operation %q", platform, lost)
		}
		if extra := slices.DeleteFunc([]string{"http://gateway.example", "ws://gateway.example", "/door/knock"}, missing); len(extra) > 0 {
			t.Errorf("%s: unexpected %q", platform, extra)
		}
	}
}
