//ff:func feature=openapi type=test control=iteration dimension=1
//ff:what originFile — URL 이스케이프는 풀고, 스킴 있는 주소와 못 읽는 문자열은 그대로
package openapi

import "testing"

func TestOriginFile(t *testing.T) {
	cases := map[string]string{"dir/a%20b.yaml": "dir/a b.yaml", "./a:b.yaml": "./a:b.yaml", "http://h/x.yaml": "http://h/x.yaml", "%zz": "%zz"}
	for in, want := range cases {
		if got := originFile(in); got != want {
			t.Errorf("%q: got %q, want %q", in, got, want)
		}
	}
}
