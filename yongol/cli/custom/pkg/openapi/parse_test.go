//ff:func feature=openapi type=test control=iteration dimension=1
//ff:what Parse — 정상 문서는 진단 0·모델·원문 위치, 적재 실패는 T 없음, 검증 실패는 T와 정렬된 진단, 지원하지 않는 버전은 적재 전 OAP-005 하나(YAML로 못 읽고 JSON으로만 읽히면 적재 뒤 판별)
package openapi

import (
	"reflect"
	"testing"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestParse(t *testing.T) {
	doc, ds := Parse("api.yaml", []byte(validDoc))
	if len(ds) != 0 || doc.T == nil {
		t.Fatalf("valid: %v", ds)
	}
	op := doc.T.Paths.Value("/users/{id}").Get
	if op.OperationID != "GetUser" || op.Extensions["x-yongol-token-type"] != "mfa_pending" {
		t.Errorf("operation: %+v", op)
	}
	if got := PosOf(op.Origin.Key); got != (diagnostic.Pos{File: "api.yaml", Line: 7, Col: 5}) {
		t.Errorf("operation origin: %+v", got)
	}
	if v := doc.T.Components.Schemas["User"].Value; v.Properties["name"].Value.MaxLength == nil {
		t.Errorf("maxLength not read")
	}

	doc, ds = Parse("api.yaml", []byte("openapi: [\n"))
	if doc.T != nil || len(ds) != 1 || ds[0].Code != CodeSyntax {
		t.Errorf("syntax: T=%v diags=%v", doc.T, ds)
	}

	bad := "openapi: 3.1.0\ninfo:\n  title: t\n  version: \"1\"\n  x-yongol-what: 1\npaths:\n  /a:\n    get:\n      operationID: A\n      responses:\n        \"200\": {description: ok}\n"
	doc, ds = Parse("api.yaml", []byte(bad))
	if doc.T == nil {
		t.Fatal("validation failure must keep T")
	}
	if got, want := diagLines(ds), []string{"5:3 OAV-002", "9:7 OAV-001"}; !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}

	for src, want := range map[string]string{
		"openapi: 3.0.3\ninfo: {title: t, version: 1}\npaths: {$ref: '#/nope'}\n":      "1:10 OAP-005",
		"swagger: \"2.0\"\ninfo: {title: t, version: \"1\"}\npaths: {}\n":              "1:1 OAP-005",
		`{"openapi": "3.0.3", "info": {"title": "a\/b", "version": "1"}, "paths": {}}`: "0:0 OAP-005",
	} {
		doc, ds = Parse("api.yaml", []byte(src))
		if got := diagLines(ds); doc.T != nil || !reflect.DeepEqual(got, []string{want}) {
			t.Errorf("%q: T=%v diags=%v", src, doc.T, ds)
		}
	}
	doc, ds = Parse("api.yaml", []byte(`{"openapi": "3.1.0", "info": {"title": "a\/b", "version": "1"}, "paths": {}}`))
	if doc.T == nil || len(ds) != 0 {
		t.Errorf("JSON that YAML rejects (\\/ escape): T=%v diags=%v", doc.T, ds)
	}
}
