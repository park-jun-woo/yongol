//ff:func feature=tangdown type=test control=sequence
//ff:what isExportedIdent — 밑줄 없는 Go 공개 식별자만 참인지 본다
package tangdown

import "testing"

func TestIsExportedIdent(t *testing.T) {
	if !isExportedIdent("GetUser2") {
		t.Error("GetUser2 should be exported")
	}
	if isExportedIdent("getUser") || isExportedIdent("Get_User") || isExportedIdent("") {
		t.Error("getUser, Get_User and empty should not be exported idents")
	}
}
