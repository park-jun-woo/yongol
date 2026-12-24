//ff:func feature=oatg type=test control=sequence
//ff:what fold — kebab·snake·camel 꼴이 같은 이름으로 접힌다
package oatg

import "testing"

func TestFold(t *testing.T) {
	if fold("reauth-token") != "reauthtoken" || fold("reauth_token") != fold("ReauthToken") || fold("X-Request-Id") != "xrequestid" {
		t.Fatal(fold("reauth-token"))
	}
}
