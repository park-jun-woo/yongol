//ff:func feature=manifest type=test control=sequence
//ff:what Parse 위치 — 키 경로·목록 항목·문서 시작이 정확한 줄·열로 적히고, 적히지 않은 경로는 Source.At이 조상 위치로 떨어진다
package manifest

import (
	"testing"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestParsePosition(t *testing.T) {
	src := mustParse(t, fullManifest()).Source
	if src.File != "manifest.yaml" {
		t.Errorf("Source.File = %q", src.File)
	}
	expectPos(t, src, "", 1, 1)
	expectPos(t, src, "backend", 5, 1)
	expectPos(t, src, "backend.http.port", 8, 5)
	expectPos(t, src, "backend.http.trusted_proxies", 9, 5)
	expectPos(t, src, "backend.http.trusted_proxies[0]", 10, 9)
	expectPos(t, src, "backend.http.trusted_proxies[1]", 11, 9)
	expectPos(t, src, "backend.rate_limit.Login", 13, 5)
	expectPos(t, src, "backend.rate_limit.Login.period", 15, 7)
	expectPos(t, src, "backend.auth.claims", 19, 5)
	expectPos(t, src, "backend.auth.claims.ID", 20, 7)
	expectPos(t, src, "backend.auth.claims.Email", 21, 7)
	expectPos(t, src, "backend.auth.access_token_ttl", 23, 5)
	expectPos(t, src, "backend.observability.metrics.buckets[2]", 26, 25)
	expectPos(t, src, "backend.observability.tracing.sample_rate", 29, 7)
	expectPos(t, src, "admin", 32, 1)
	expectPos(t, src, "admin.route_prefix", 33, 3)
	expectPos(t, src, "admin.domains[0]", 34, 13)
	at := func(path string) diagnostic.Pos { p := src.At(path); p.File = ""; return p }
	if p := at("backend.auth.claims.Role"); p != (diagnostic.Pos{Line: 19, Col: 5}) {
		t.Errorf("At(missing claim) = %+v, want claims key 19:5", p)
	}
	if p := at("backend.http.trusted_proxies[5]"); p != (diagnostic.Pos{Line: 9, Col: 5}) {
		t.Errorf("At(missing item) = %+v, want trusted_proxies 9:5", p)
	}
	if p := at("backend.cors.enabled"); p != (diagnostic.Pos{Line: 5, Col: 1}) {
		t.Errorf("At(missing block) = %+v, want backend 5:1", p)
	}
	if p := at("admin.auth_mode"); p != (diagnostic.Pos{Line: 32, Col: 1}) {
		t.Errorf("At(missing app key) = %+v, want admin 32:1", p)
	}
	if p := at("session.backend"); p != (diagnostic.Pos{Line: 1, Col: 1}) {
		t.Errorf("At(unwritten top-level) = %+v, want document start 1:1", p)
	}
}
