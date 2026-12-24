//ff:func feature=cli type=test control=sequence
//ff:what hasAnyPrefix — SSOT 접두사가 접두사 중 하나와 정확히 같으면 참, 교차 코드는 앞 두 글자 SSOT로 세지 않는다
package cli

import "testing"

func TestHasAnyPrefix(t *testing.T) {
	if !hasAnyPrefix("YGV-001", []string{"TG", "YG"}) || hasAnyPrefix("FTP-001", []string{"TG", "YG"}) || hasAnyPrefix("x", nil) {
		t.Fatal("hasAnyPrefix")
	}
	if hasAnyPrefix("FTOAV-001", []string{"FT"}) || hasAnyPrefix("STOAV-001", []string{"ST"}) || !hasAnyPrefix("FTOAV-001", []string{"FTOA"}) || hasAnyPrefix("FT", []string{"FT"}) {
		t.Fatal("hasAnyPrefix: cross codes")
	}
}
