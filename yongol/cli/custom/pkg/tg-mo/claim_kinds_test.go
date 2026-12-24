//ff:func feature=tgmo type=test control=iteration dimension=1
//ff:what claimKinds — 클레임마다 JWT 키의 kebab 이름에 클레임 형의 값 꼴, 없으면 빈 표
package tgmo

import (
	"testing"

	"github.com/park-jun-woo/yongol/pkg/manifest"
)

func TestClaimKinds(t *testing.T) {
	if got := claimKinds(nil); got == nil || len(got) != 0 {
		t.Fatalf("nil claims: %v", got)
	}
	got := claimKinds(map[string]manifest.Claim{
		"UserID": {Key: "user_id", Type: "int64"},
		"Email":  {Key: "email", Type: "string"},
		"Roles":  {Key: "UserRoles", Type: "[]string"},
		"Ratio":  {Key: "ratio", Type: "float64"},
	})
	want := map[string]valueKind{"user-id": valueInteger, "email": valueString, "user-roles": valueArray, "ratio": valueUnknown}
	if len(got) != len(want) {
		t.Fatalf("claimKinds: %v", got)
	}
	for k, v := range want {
		if k2, ok := got[k]; !ok || k2 != v {
			t.Fatalf("claimKinds[%q] = %q (%v), want %q; all %v", k, k2, ok, v, got)
		}
	}
}
