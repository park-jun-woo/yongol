//ff:func feature=manifest type=test control=sequence
//ff:what mx02Sizes — 읽히는 크기는 통과, R-50 10M·1.5MiB와 overrides의 잘못된 값은 걸린다
package manifest

import "testing"

func TestMx02Sizes(t *testing.T) {
	expectFindings(t, mx02Sizes(testInput(t, "kind: Project\n")))
	ok := "backend:\n  http:\n    body_limit: 10MiB\n    multipart_limit: 500KB\n    header_limit: \"1024\"\n"
	expectFindings(t, mx02Sizes(testInput(t, ok)))
	// R-50 regression: "10M" and "1.5MiB" are not readable.
	bad := "backend:\n  http:\n    body_limit: 10M\n    multipart_limit: 1.5MiB\n    header_limit: 1kb\n"
	expectFindings(t, mx02Sizes(testInput(t, bad)), "backend.http.body_limit", "backend.http.multipart_limit")
	ov := "backend:\n  http:\n    overrides:\n      Upload:\n        body_limit: big\n        multipart_limit: 2GiB\n      Nothing:\n      Other:\n        multipart_limit: x\n"
	expectFindings(t, mx02Sizes(testInput(t, ov)), "backend.http.overrides.Other.multipart_limit", "backend.http.overrides.Upload.body_limit")
}
