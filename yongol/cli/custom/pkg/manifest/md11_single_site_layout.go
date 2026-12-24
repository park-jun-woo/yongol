//ff:func feature=manifest type=rule control=iteration dimension=1
//ff:what md11SingleSiteLayout — specs 폴더 바로 아래에 app 항목(api/·services/·frontend/·style.css·tests/·features.yaml)이 있다: 은퇴한 단일 사이트 배치(specs 폴더를 알 때만)
package manifest

import (
	"os"
	"path/filepath"

	policy "github.com/park-jun-woo/yongol/pkg/manifest/internal/manifest"
)

// md11SingleSiteLayout finds an app entry (api/, services/, frontend/,
// style.css, tests/, features.yaml) directly in the specs folder: the retired single-site
// layout. Nothing reads it any more; it belongs in an app folder
// specs/<app>/. Only with the specs folder known (Options.Dir). The
// finding is at the document root.
func md11SingleSiteLayout(in *input) []Finding {
	if in.dir == "" {
		return nil
	}
	var out []Finding
	for _, item := range appItems {
		if _, err := os.Stat(filepath.Join(in.dir, item)); !manifestCase(policy.CheckingMFV068, map[string]any{"exists": err == nil, "directory": in.dir}) {
			continue
		}
		out = append(out, Finding{Path: "", Message: "specs folder holds " + item + " directly (the retired single-site layout); move it into an app folder specs/<app>/" + item})
	}
	return out
}
