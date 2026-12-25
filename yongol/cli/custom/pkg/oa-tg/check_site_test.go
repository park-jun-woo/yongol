//ff:func feature=oatg type=test control=sequence
//ff:what Check — 단일 app에 단일 사이트를 주면 그 페이지가 읽는 query만 OATGL-001에서 빠지고, 사이트가 없거나 nil·둘 이상이거나 app이 둘이면 그대로다
package oatg

import (
	"strings"
	"testing"

	"github.com/park-jun-woo/yongol/pkg/openapi"
	"github.com/park-jun-woo/yongol/pkg/tangdown"
)

func TestCheckSite(t *testing.T) {
	api := parseAPI(t, strings.Replace(testAPI, "        - {name: tag, in: query, schema: {type: string}}\n",
		"        - {name: tag, in: query, schema: {type: string}}\n        - {name: page, in: query, schema: {type: string}}\n", 1))
	set := &tangdown.Set{Docs: []*tangdown.Document{parseDoc(t, "services/post/ListPosts.md", testDoc("ListPosts", "{title: \"x\"} 로 `response`.`JSON` 한다"))}}
	site := parseSite(t, map[string]string{"posts.html": "<main data-route=\"/posts\"><div data-component=\"post-list\" data-in='{a: ctx[\"query\"][\"tag\"]}'></div></main>\n"})
	apis := map[string]*openapi.Document{"shop": api}
	if got := Check(set, apis, nil, site); len(got) != 1 || got[0].Code != CodeOATGL001 || !strings.Contains(got[0].Message, `"page"`) {
		t.Fatalf("site: %v", got)
	}
	if got := Check(set, apis, nil); len(got) != 2 {
		t.Fatalf("no site: %v", got)
	}
	if got := Check(set, apis, nil, nil); len(got) != 2 {
		t.Fatalf("nil site: %v", got)
	}
	if got := Check(set, apis, nil, site, site); len(got) != 2 {
		t.Fatalf("two sites: %v", got)
	}
	if got := Check(set, map[string]*openapi.Document{"shop": api, "admin": nil}, nil, site); len(got) != 2 {
		t.Fatalf("two apps: %v", got)
	}
}
