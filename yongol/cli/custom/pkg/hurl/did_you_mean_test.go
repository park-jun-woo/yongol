//ff:func feature=hurl type=test control=iteration dimension=1
//ff:what didYouMean — 대소문자 무시 편집 거리 1 이하의 첫 후보를 제안, 없거나 후보가 없으면 기본 문장
package hurl

import "testing"

func TestDidYouMean(t *testing.T) {
	const dflt = "Valid values are GET, HEAD, POST, PUT"
	verbs := []string{"GET", "HEAD", "POST", "PUT"}
	cases := []struct {
		valid  []string
		actual string
		want   string
	}{
		{verbs, "get", "Did you mean GET?"},
		{verbs, "GE", "Did you mean GET?"},
		{verbs, "GETS", "Did you mean GET?"},
		{verbs, "pot", "Did you mean POST?"},
		{verbs, "PUTT", "Did you mean PUT?"},
		{verbs, "GTE", dflt},
		{verbs, "", dflt},
		{verbs, "DELETE", dflt},
		{nil, "GET", dflt},
		{[]string{"ms", "s"}, "m", "Did you mean ms?"},
		{[]string{"ms", "s"}, "", "Did you mean s?"},
	}
	for _, c := range cases {
		if got := didYouMean(c.valid, c.actual, dflt); got != c.want {
			t.Errorf("didYouMean(%q, %q) = %q, want %q", c.valid, c.actual, got, c.want)
		}
	}
}
