//ff:func feature=cli type=test control=sequence
//ff:what checkTangdown — services 없는 PATH는 YGP-002 진단, specs 폴더는 services가 있는 app마다, app 폴더 하나, 파일 하나만, 파싱 실패면 검사 생략, manifest backend.tangdown: en이면 영어 문서를 파싱한다; manifest 없음·backend.tangdown 없음은 그 진단만(파싱 안 함)
package cli

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/park-jun-woo/yongol/pkg/tangdown"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestCheckTangdown(t *testing.T) {
	empty := t.TempDir()
	if diags := checkTangdown(empty, true, checkOptions{}); len(diags) != 1 || diags[0].Code != tangdown.CodeLayout || diags[0].File != empty {
		t.Errorf("no services: %v", diags)
	}
	gozhip := tangdownAppSpecs(t, tangdownGozhip, "admin")
	if all := checkTangdown(gozhip, true, checkOptions{}); !diagnostic.Generable(all) {
		t.Errorf("gozhip specs: %v", all)
	}
	if all := checkTangdown(filepath.Join(gozhip, "admin"), true, checkOptions{}); !diagnostic.Generable(all) {
		t.Errorf("gozhip app: %v", all)
	}
	dir := writeTree(t, map[string]string{"manifest.yaml": goodManifest, "shop/services/posts.md": "# posts\n", "shop/services/users.md": "# users\n"})
	diags := checkTangdown(filepath.Join(dir, "shop", "services", "posts.md"), false, checkOptions{})
	if len(diags) != 1 || diags[0].Code != tangdown.CodeNotTangdown || filepath.Base(diags[0].File) != "posts.md" {
		t.Errorf("file: %v", diags)
	}
	if diags := checkTangdown(dir, true, checkOptions{}); len(diags) != 2 {
		t.Errorf("specs: %v", diags)
	}
	noKey := writeTree(t, map[string]string{"manifest.yaml": strings.Replace(goodManifest, "  tangdown: ko\n", "", 1), "shop/services/x/Op.md": "not tangdown\n"})
	if diags := checkTangdown(noKey, true, checkOptions{}); len(diags) != 1 || diags[0].Code != "MFV-060" {
		t.Errorf("no backend.tangdown: only MFV-060, nothing parsed: %v", diags)
	}
	enDoc := "# Op\n\n## tangdown:Subject\n- this document is `Op` of `p`\n\n## tangdown:Cases\n- in case of `go`\n  1. `step` is a general rule\n"
	en := writeTree(t, map[string]string{"manifest.yaml": strings.Replace(goodManifest, "  tangdown: ko\n", "  tangdown: en\n", 1), "shop/services/x/Op.md": enDoc})
	if slices.ContainsFunc(checkTangdown(en, true, checkOptions{}), func(d diagnostic.Diagnostic) bool { return strings.HasPrefix(d.Code, "TGP-") }) {
		t.Errorf("backend.tangdown: en does not parse the English document")
	}
	ko := writeTree(t, map[string]string{"manifest.yaml": goodManifest, "shop/services/x/Op.md": enDoc})
	if !slices.ContainsFunc(checkTangdown(ko, true, checkOptions{}), func(d diagnostic.Diagnostic) bool { return strings.HasPrefix(d.Code, "TGP-") }) {
		t.Errorf("backend.tangdown: ko parses an English document")
	}
}
