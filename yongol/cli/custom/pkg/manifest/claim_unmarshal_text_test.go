//ff:func feature=manifest type=test control=sequence
//ff:what Claim.UnmarshalText — key:type, key만, 빈 키와 두 번째 콜론은 오류
package manifest

import "testing"

func TestClaimUnmarshalText(t *testing.T) {
	var c Claim
	if err := c.UnmarshalText([]byte("id:int64")); err != nil || c.Key != "id" || c.Type != "int64" {
		t.Errorf("key:type: %+v %v", c, err)
	}
	c = Claim{}
	if err := c.UnmarshalText([]byte("roles")); err != nil || c.Key != "roles" || c.Type != "" {
		t.Errorf("key only: %+v %v", c, err)
	}
	if err := c.UnmarshalText([]byte(":int64")); err == nil {
		t.Error("empty key must fail")
	}
	if err := c.UnmarshalText([]byte("")); err == nil {
		t.Error("empty text must fail")
	}
	if err := c.UnmarshalText([]byte("a:b:c")); err == nil {
		t.Error("a second colon must fail (MFP-008)")
	}
}
