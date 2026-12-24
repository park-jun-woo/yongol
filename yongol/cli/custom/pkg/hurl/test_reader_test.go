//ff:func feature=hurl type=test-helper control=sequence
//ff:what testReader — 시험용 reader: 파일 "t.hurl", 1:1에서 시작, 무시 진단 목록은 새로
package hurl

import "github.com/tangine/tangstd/go/pkg/diagnostic"

// testReader returns a reader over text starting at t.hurl:1:1 with a fresh
// ignored-diagnostics slice (reachable as *r.ignored).
func testReader(text string) *reader {
	return newReader(text, diagnostic.Pos{File: "t.hurl", Line: 1, Col: 1}, &[]diagnostic.Diagnostic{})
}
