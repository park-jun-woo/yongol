//ff:func feature=ftoa type=test control=sequence
//ff:what 복합 카탈로그 — HTTP path가 없는 op는 OpenAPI에 없어도 되고, OpenAPI에 있으면 path가 빠졌다고 알린다
package ftoa

import (
	"strings"
	"testing"

	"github.com/park-jun-woo/yongol/pkg/features"
	"github.com/park-jun-woo/yongol/pkg/openapi"
)

func TestUnroutedOps(t *testing.T) {
	f := parseFeatures(t, "features:\n  - id: a\n    ops:\n      - {op: GetA, path: [GET /a, tool a], public: true}\n      - {op: Rebuild, path: tool rebuild}\n")
	f.Mode = features.ModeMixed
	const route = "openapi: 3.1.0\ninfo: {title: t, version: \"1\"}\npaths:\n  /a:\n    get:\n      operationId: GetA\n      responses:\n        \"200\": {description: ok}\n"
	if got := Check(f, map[string]*openapi.Document{"shop": parseAPI(t, route)}); len(got) != 0 {
		t.Fatalf("command op: %v", got)
	}
	extra := route + "    post:\n      operationId: Rebuild\n      responses:\n        \"200\": {description: ok}\n"
	got := Check(f, map[string]*openapi.Document{"shop": parseAPI(t, extra)})
	if len(got) != 1 || got[0].Code != CodeFTOAV002 || !strings.Contains(got[0].Message, "has no HTTP path") {
		t.Fatalf("route of a command op: %v", got)
	}
	if got := Check(f, nil); len(got) != 1 || got[0].Code != CodeFTOAV001 || got[0].Line != 4 {
		t.Fatalf("no OpenAPI contract: %v", got)
	}
}
