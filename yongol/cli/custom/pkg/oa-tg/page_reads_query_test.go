//ff:func feature=oatg type=test control=iteration dimension=1
//ff:what pageReadsQuery — component·fetch·action data-in의 ctx["query"] 읽기(중첩 포함)만 세고, 리터럴·out·다른 키·다른 이름·다른 경로·레이아웃·비GET은 세지 않는다
package oatg

import (
	"testing"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/park-jun-woo/stml"
)

func TestPageReadsQuery(t *testing.T) {
	op := operation{Method: "GET", Route: "/posts/{id}", Op: &openapi3.Operation{Parameters: openapi3.Parameters{{Value: openapi3.NewQueryParameter("tag")}}}}
	page := func(route, body string) map[string]string {
		return map[string]string{"posts.html": "<main data-route=\"" + route + "\">" + body + "</main>\n"}
	}
	component := func(in string) string { return "<div data-component=\"post-list\" data-in='" + in + "'></div>" }
	for name, c := range map[string]struct {
		files map[string]string
		want  bool
	}{
		"component": {page("/posts/:id", component(`{a: ctx["query"]["tag"]}`)), true},
		"fetch":     {page("/posts/:id", `<section data-fetch="ListPosts" data-in='{tag: ctx["query"]["tag"]}' data-out='ctx["posts"]'></section>`), true},
		"action":    {page("/posts/:id", `<section data-action="CreatePost" data-in='{tag: ctx["query"]["tag"]}' data-out='ctx["made"]'></section>`), true},
		"object":    {page("/posts/:id", component(`{a: {b: ctx["query"]["tag"]}}`)), true},
		"array":     {page("/posts/:id", component(`{a: [1, ctx["query"]["tag"]]}`)), true},
		"write":     {page("/posts/:id", `<div data-component="post-list" data-out='{changed: ctx["query"]["tag"]}'></div>`), false},
		"literal":   {page("/posts/:id", component(`{tag: "tag", b: "ctx[\"query\"][\"tag\"]"}`)), false},
		"out":       {page("/posts/:id", `<section data-fetch="ListPosts" data-out='ctx["tag"]'></section>`), false},
		"route key": {page("/posts/:id", component(`{tag: ctx["route"]["tag"]}`)), false},
		"other":     {page("/posts/:id", component(`{tag: ctx["query"]["Tag"]}`)), false},
		"route":     {page("/posts/:PostID", component(`{a: ctx["query"]["tag"]}`)), false},
		"layout": {map[string]string{
			"posts.html":        "<main data-route=\"/posts/:id\" data-layout=\"main\"></main>\n",
			"layouts/main.html": "<div>" + component(`{a: ctx["query"]["tag"]}`) + "<slot data-outlet></slot></div>\n",
		}, false},
	} {
		site := parseSite(t, c.files)
		if got := pageReadsQuery(site, op, "tag"); got != c.want {
			t.Errorf("%s: %v", name, got)
		}
		post := op
		post.Method = "POST"
		if pageReadsQuery(site, post, "tag") {
			t.Errorf("%s: POST", name)
		}
	}
	if pageReadsQuery(nil, op, "tag") || pageReadsQuery(&stml.Site{Pages: []*stml.Page{nil}}, op, "tag") {
		t.Error("no page")
	}
}
