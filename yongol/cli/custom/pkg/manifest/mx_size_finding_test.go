//ff:func feature=manifest type=test control=sequence
//ff:what mxSizeFinding — 빈 값·읽히는 크기는 통과, 읽히지 않는 값은 그 경로에서 까닭과 함께 걸린다
package manifest

import "testing"

func TestMxSizeFinding(t *testing.T) {
	expectFindings(t, mxSizeFinding("backend.http.body_limit", ""))
	expectFindings(t, mxSizeFinding("backend.http.body_limit", "10MiB"))
	got := mxSizeFinding("backend.http.body_limit", "-1")
	expectFindings(t, got, "backend.http.body_limit")
	if want := `backend.http.body_limit "-1" is not a size (negative); use a byte count or B/KB/MB/GB/TB/KiB/MiB/GiB/TiB such as "10MiB"`; got[0].Message != want {
		t.Fatalf("message %q, want %q", got[0].Message, want)
	}
}
