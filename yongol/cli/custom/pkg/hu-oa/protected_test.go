//ff:func feature=huoa type=test control=sequence
//ff:what protected — op 자신의 security(빈 것 포함)가 문서 전역보다 앞서고, 둘 다 없으면 공개
package huoa

import "testing"

func TestProtected(t *testing.T) {
	doc := parseAPI(t, testSecureAPI)
	got := map[string]bool{}
	for _, o := range appOperations("shop", doc) {
		got[o.ID] = protected(doc.T, o.Op)
	}
	if got["Login"] || !got["GetMe"] || !got["CreatePost"] {
		t.Fatalf("secure: %v", got)
	}
	plain := parseAPI(t, testAPI)
	for _, o := range appOperations("shop", plain) {
		if protected(plain.T, o.Op) {
			t.Fatalf("no security: %s", o.ID)
		}
	}
}
