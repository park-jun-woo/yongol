//ff:func feature=manifest type=test control=sequence
//ff:what md15ContractMissing — 복합에서 계약 없는 app과 아무도 갖지 않은 계약을 찾고, 폴더를 모르거나 계약 하나이거나 상속이면 보지 않는다. noRoutes도 같은 폴더로 본다
package manifest

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestMd15ContractMissing(t *testing.T) {
	dir := t.TempDir()
	writeTestFile(t, filepath.Join(dir, "web", "api", "openapi.yaml"), nil)
	writeTestFile(t, filepath.Join(dir, "bare", "features.yaml"), nil)
	in := testInput(t, "backend: {controller: [openapi, opencli]}\n")
	expectFindings(t, md15ContractMissing(in))
	in.dir = dir
	got := md15ContractMissing(in)
	expectFindings(t, got, "backend.controller", "backend.controller")
	if !strings.Contains(got[0].Message, `app "bare" has none`) || !strings.Contains(got[1].Message, "declares opencli, but no app has <app>/api/opencli.yaml") {
		t.Errorf("messages: %v", got)
	}
	writeTestFile(t, filepath.Join(dir, "bare", "api", "opencli.yaml"), nil)
	expectFindings(t, md15ContractMissing(in))
	expectFindings(t, md04RoutePrefixUnique(in))
	writeTestFile(t, filepath.Join(dir, "bare", "api", "openapi.yaml"), nil)
	expectFindings(t, md04RoutePrefixUnique(in), "web.route_prefix")

	empty := t.TempDir()
	in.dir = empty
	expectFindings(t, md15ContractMissing(in), "backend.controller", "backend.controller")
	in.m.Extends = "../base"
	expectFindings(t, md15ContractMissing(in))
	one := testInput(t, "backend: {controller: opencli}\n")
	one.dir = empty
	expectFindings(t, md15ContractMissing(one))
}
