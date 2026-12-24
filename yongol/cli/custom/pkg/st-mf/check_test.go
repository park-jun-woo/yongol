//ff:func feature=stmf type=test control=iteration dimension=1
//ff:what Check — 인증 방식(bearer·hybrid·cookie·app별), 레이아웃 data-logout, 사이트맵 역할, 맨 session 쓰기, refresh만 쓰기의 판정
package stmf

import (
	"fmt"
	"slices"
	"testing"
)

func TestCheck(t *testing.T) {
	app := &appSite{Mode: "bearer", Protected: []call{{}}, Writes: []sessionWrite{{Field: "refresh"}, {Field: "refresh"}}}
	in := &input{Apps: []*appSite{app}}
	in.Auth.RefreshField = "refresh"
	if got := stmfv001ProtectedNoToken(in); len(got) != 1 {
		t.Errorf("repeated refresh writes: %v", got)
	}
	app.Writes = append(app.Writes, sessionWrite{Field: "other"})
	if got := stmfv001ProtectedNoToken(in); len(got) != 0 {
		t.Errorf("field reported by STMFV-003: %v", got)
	}

	const (
		bearer = "backend:\n  auth: {type: jwt, mode: bearer}\nfrontend:\n  auth: {token_field: access_token, refresh_field: refresh_token}\n"
		hybrid = "backend:\n  auth: {type: jwt, mode: hybrid}\nfrontend:\n  auth: {token_field: access_token}\n"
		cookie = "backend:\n  auth: {type: jwt, mode: cookie}\nfrontend:\n  auth: {token_field: access_token}\n"
		perApp = "backend:\n  auth: {type: jwt, mode: cookie}\nblog: {auth_mode: bearer}\nfrontend:\n  auth: {token_field: access_token}\n"
		list   = "<main data-route=\"/posts\" data-access=\"auth\">\n  <section data-fetch=\"ListPosts\" data-out='ctx[\"posts\"]'></section>\n  <section data-component=\"post-list\" data-in='{posts: ctx[\"posts\"]}'></section>\n</main>\n"
		layout = "<main data-route=\"/me\" data-access=\"auth\" data-layout=\"app\"></main>\n<!-- layouts/app.html -->\n<div><header data-component=\"app-header\" data-logout=\"Logout\"></header><main><slot data-outlet></slot></main></div>\n"
		login  = "<!-- login.html -->\n<main data-route=\"/login\" data-access=\"guest\">\n  <form data-component=\"login-form\" data-out='{submit: ctx[\"login\"]}'></form>\n  <section data-action=\"Login\" data-in='ctx[\"login\"]' data-out='%s'></section>\n</main>\n"
	)
	loginOut := func(out string) string { return fmt.Sprintf(login, out) }
	cases := []struct {
		name, manifest, frontend string
		want                     []string
	}{
		{"bearer protected no token", bearer, list, []string{CodeSTMFV001}},
		{"hybrid protected no token", hybrid, list, []string{CodeSTMFV001}},
		{"cookie protected no token", cookie, list, nil},
		{"app auth_mode wins", perApp, list, []string{CodeSTMFV001}},
		{"layout logout is a protected call", bearer, layout, []string{CodeSTMFV001}},
		{"refresh write only", bearer, list + loginOut(`{refresh_token: ctx["session"]["refresh_token"]}`), []string{CodeSTMFV001}},
		{"token and refresh", bearer, list + loginOut(`{access_token: ctx["session"]["access_token"], refresh_token: ctx["session"]["refresh_token"]}`), nil},
		{"token without refresh", bearer, list + loginOut(`{access_token: ctx["session"]["access_token"]}`), []string{CodeSTMFL002}},
		{"wrong field counts as token write", hybrid, list + loginOut(`{access_token: ctx["session"]["token"]}`), []string{CodeSTMFV003}},
		{"bare session", hybrid, list + loginOut(`ctx["session"]`), []string{CodeSTMFV003}},
		{"token write unused", hybrid, loginOut(`{access_token: ctx["session"]["access_token"]}`), []string{CodeSTMFL001}},
		{"cookie token write unused", cookie, loginOut(`{access_token: ctx["session"]["access_token"]}`), nil},
		{"no frontend.auth", "backend:\n  auth: {type: jwt}\n", list + loginOut(`{access_token: ctx["session"]["access_token"]}`), []string{CodeSTMFV003}},
		{"sitemap roles", "roles:\n  - {id: editor, desc: 고친다}\n", "<main data-route=\"/posts\"></main>\n<!-- sitemap.html -->\n<nav data-sitemap data-access=\"auth\" data-roles=\"editor, admin\">\n  <ul>\n    <li data-page=\"page\" data-roles=\"editr\">글</li>\n  </ul>\n</nav>\n", []string{CodeSTMFV002}},
	}
	for _, c := range cases {
		diags, _ := checkSource(t, fixture(c.manifest, c.frontend))
		var got []string
		for _, d := range diags {
			got = append(got, d.Code)
		}
		slices.Sort(got)
		want := slices.Clone(c.want)
		slices.Sort(want)
		if !slices.Equal(got, want) {
			t.Errorf("%s: got %v, want %v", c.name, diags, c.want)
		}
	}
	if got := Check(nil, nil, nil); got != nil {
		t.Errorf("nil manifest: %v", got)
	}
}
