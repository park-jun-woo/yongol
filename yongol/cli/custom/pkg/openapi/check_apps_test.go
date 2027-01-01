//ff:func feature=openapi type=test control=sequence
//ff:what CheckApps — 두 app이 같은 operationId를 쓰면 이름 순 뒤 app의 operationId 자리에 OAV-008, 한 app 안·nil 문서·빈 id는 아니다
package openapi

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestCheckApps(t *testing.T) {
	op := func(app, id string) string {
		return "# specs/" + app + "/api/openapi.yaml\nopenapi: 3.1.0\ninfo: {title: t, version: \"1\"}\npaths:\n  /a:\n    get:\n      operationId: " + id + "\n      responses:\n        \"200\": {description: ok}\n"
	}
	docs := exampleApps(t, op("public", "Get")+"---\n"+op("admin", "Get")+"---\n"+op("shop", "Other"))
	docs["broken"] = &Document{File: "x"}
	docs["none"] = nil
	ds := CheckApps(docs)
	if len(ds) != 1 || ds[0].Code != CodeOperationIDApps || ds[0].Line != 7 || ds[0].Col != 7 ||
		!strings.HasSuffix(filepath.ToSlash(ds[0].File), "public/api/openapi.yaml") || !strings.Contains(ds[0].Message, "already declared by app admin") {
		t.Fatalf("got %v", ds)
	}
	if ds := CheckApps(exampleApps(t, op("admin", "Get"))); len(ds) != 0 {
		t.Errorf("one app: %v", ds)
	}
}
