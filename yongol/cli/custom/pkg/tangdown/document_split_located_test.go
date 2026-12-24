//go:build ignore

// 지울 파일: tangdown 오류 문자열("path:line: message")을 자르지 않고 diag.FromError로 코드·줄·열을 받는다(2026-12-05 TANGDOWN 패키지 이행). 사용자 허가를 받아 저장소에서 뺀다.

//ff:func feature=tangdown type=test control=iteration dimension=1
//ff:what Document.splitLocated — "path:line: message"의 줄·문구를 떼고, 다른 경로·줄 없음·숫자 아닌 줄은 0
package tangdown

import "testing"

func TestDocumentSplitLocated(t *testing.T) {
	d := &Document{Path: "p.md"}
	cases := []struct {
		text string
		line int
		msg  string
	}{
		{"p.md:7: duplicate case", 7, "duplicate case"},
		{"q.md:3: other file", 0, "q.md:3: other file"},
		{"p.md: whole file", 0, "whole file"},
		{"p.md:x: not a line", 0, "x: not a line"},
	}
	for _, c := range cases {
		line, msg := d.splitLocated(c.text)
		if line != c.line || msg != c.msg {
			t.Errorf("splitLocated(%q) = %d, %q; want %d, %q", c.text, line, msg, c.line, c.msg)
		}
	}
}
