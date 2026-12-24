//ff:func feature=cli type=test control=sequence
//ff:what TestCheckAsyncAPI — 파일·app 폴더·명세 폴더의 단독 검사, 없는 계약(AAP-001), app끼리 경로 중복(AAV-014)
package cli

import (
	"maps"
	"path/filepath"
	"strings"
	"testing"
)

func TestCheckAsyncAPI(t *testing.T) {
	const doc = "relay/api/asyncapi.yaml"
	dir := writeTree(t, asyncSpecs)
	if ds := checkAsyncAPI(filepath.Join(dir, doc), false, checkOptions{}); len(ds) != 0 {
		t.Errorf("file: %v", ds)
	}
	if ds := checkAsyncAPI(filepath.Join(dir, "relay"), true, checkOptions{}); len(ds) != 0 {
		t.Errorf("app: %v", ds)
	}
	if ds := checkAsyncAPI(dir, true, checkOptions{}); len(ds) != 0 {
		t.Errorf("specs: %v", ds)
	}
	two := maps.Clone(asyncSpecs)
	two["other/api/asyncapi.yaml"] = two[doc]
	if got := codesText(checkAsyncAPI(writeTree(t, two), true, checkOptions{})); got != "AAV-014" {
		t.Errorf("same path: %s", got)
	}
	two["manifest.yaml"] += "other:\n  route_prefix: /other\n"
	if got := codesText(checkAsyncAPI(writeTree(t, two), true, checkOptions{})); got != "" {
		t.Errorf("different prefixes: %s", got)
	}
	delete(two, doc)
	delete(two, "other/api/asyncapi.yaml")
	if got := codesText(checkAsyncAPI(writeTree(t, two), true, checkOptions{})); !strings.HasPrefix(got, "AAP-001") {
		t.Errorf("no contract: %s", got)
	}
}
