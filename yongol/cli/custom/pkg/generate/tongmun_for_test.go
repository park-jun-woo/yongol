//ff:func feature=generate type=test control=sequence
//ff:what tongmunFor 시험 — tongmun일 때만 값이 있고 JWT 값과 CSRF는 없다. 서비스 헤더는 op, 경로, 참조로 선언한 것을 모두 찾는다
package generate

import (
	"slices"
	"testing"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/park-jun-woo/yongol/pkg/manifest"
)

func TestTongmunFor(t *testing.T) {
	const answer = "      responses: {\"204\": {description: ok}}\n"
	docs := []*openapi3.T{loadOpenAPI(t, "openapi: 3.1.0\ninfo: {title: t, version: \"1\"}\n"+
		"components: {parameters: {S: {name: X-Tongmun-Services, in: header, required: true, schema: {type: string}}}}\npaths:\n"+
		"  /ref:\n    get:\n      operationId: Ref\n      parameters: [{$ref: '#/components/parameters/S'}]\n"+answer+
		"  /path:\n    parameters: [{name: x-tongmun-services, in: header, schema: {type: string}}]\n    get:\n      operationId: Path\n"+answer+
		"  /query:\n    get:\n      operationId: Query\n      parameters: [{name: X-Tongmun-Services, in: query, schema: {type: string}}]\n"+answer)}
	m := &manifest.Manifest{}
	if got := tongmunFor(m, docs); got != nil {
		t.Errorf("no auth: %+v", got)
	}
	m.Backend.Auth = &manifest.Auth{Type: "jwt", Mode: "cookie"}
	if tongmunFor(m, docs) != nil || authFor(m, docs, "m") == nil || !policyFor(m).CSRF {
		t.Error("jwt has changed")
	}
	m.Backend.Auth.Type = "tongmun"
	got := tongmunFor(m, docs)
	if got == nil || !slices.Equal(got.ServicesOps, []string{"Path", "Ref"}) {
		t.Errorf("tongmun: %+v", got)
	}
	if authFor(m, docs, "m") != nil || policyFor(m).CSRF {
		t.Error("tongmun has JWT or CSRF")
	}
}
