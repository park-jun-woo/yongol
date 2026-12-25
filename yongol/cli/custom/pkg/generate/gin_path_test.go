//ff:func feature=generate type=test control=iteration dimension=1
//ff:what ginPath 시험 — 접두사와 OpenAPI 경로를 gin의 FullPath와 같은 글로 잇는다
package generate

import "testing"

func TestGinPath(t *testing.T) {
	for _, c := range [][3]string{
		{"", "/me", "/me"},
		{"/admin", "/users/{id}", "/admin/users/:id"},
		{"/admin/", "/users/{id}/keys/{keyId}", "/admin/users/:id/keys/:keyId"},
		{"/admin", "/", "/admin/"},
		{"", "/", "/"},
		{"", "/front/", "/front/"},
		{"/admin/", "/users/{id}/", "/admin/users/:id/"},
	} {
		if got := ginPath(c[0], c[1]); got != c[2] {
			t.Errorf("ginPath(%q, %q) = %q, want %q", c[0], c[1], got, c[2])
		}
	}
}
