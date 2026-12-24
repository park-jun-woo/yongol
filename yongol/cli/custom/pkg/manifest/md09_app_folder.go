//ff:func feature=manifest type=rule control=iteration dimension=1
//ff:what md09AppFolder — manifest에 블록을 적은 app에 app 폴더(specs/<app>/)가 없다(specs 폴더를 알 때만)
package manifest

import (
	"path/filepath"

	policy "github.com/park-jun-woo/yongol/pkg/manifest/internal/manifest"
)

// md09AppFolder finds an app block whose app folder specs/<app>/ does not
// exist or holds no app entry (api/, services/, frontend/, style.css,
// tests/, features.yaml). The folder is the app: a block alone declares nothing. Only
// with the specs folder known (Options.Dir).
func md09AppFolder(in *input) []Finding {
	if in.dir == "" {
		return nil
	}
	var out []Finding
	for _, n := range sortedKeys(in.m.Apps) {
		if !manifestCase(policy.CheckingMFV066, map[string]any{"hasItem": hasAppItem(filepath.Join(in.dir, n)), "directory": in.dir}) {
			continue
		}
		out = append(out, Finding{Path: n, Message: "app " + quote(n) + " has a block but no app folder " + n + "/ (with api/, services/, frontend/, style.css, tests/ or features.yaml)"})
	}
	return out
}
