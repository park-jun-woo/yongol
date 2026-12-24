//ff:func feature=features type=test control=iteration dimension=1
//ff:what segmentProblem — 빈 조각, "."/"..", 경로 변수(이름 기록·중복), 반쪽 중괄호, 쓸 수 없는 글자, 맞는 글자 조각
package features

import (
	"strings"
	"testing"
)

func TestSegmentProblem(t *testing.T) {
	vars := map[string]bool{}
	cases := []struct{ seg, want string }{
		{"", "empty segment"},
		{".", "segment . is not allowed"},
		{"..", "segment .. is not allowed"},
		{"{postId}", ""},
		{"{postId}", "path variable {postId} appears twice"},
		{"{_x1}", ""},
		{"{1x}", "whole path variable"},
		{"a{id}", "whole path variable"},
		{"{id", "whole path variable"},
		{"a b", "not allowed in a path"},
		{"a%20", "not allowed in a path"},
		{"a?b", "not allowed in a path"},
		{"v1.json", ""},
		{"password-reset", ""},
		{"~me:@x", ""},
	}
	for _, c := range cases {
		got := segmentProblem(c.seg, vars)
		if (c.want == "") != (got == "") || !strings.Contains(got, c.want) {
			t.Errorf("segmentProblem(%q) = %q, want %q", c.seg, got, c.want)
		}
	}
	if !vars["postId"] || !vars["_x1"] || len(vars) != 2 {
		t.Errorf("vars = %v", vars)
	}
}
