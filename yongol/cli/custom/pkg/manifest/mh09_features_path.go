//ff:func feature=manifest type=rule control=sequence
//ff:what mh09FeaturesPath — features가 app 폴더 기준 깨끗한 상대 경로(manifest.yaml이 아닌 .yaml 파일 또는 하위 폴더)가 아니다
package manifest

import (
	"path"
	"strings"

	policy "github.com/park-jun-woo/yongol/pkg/manifest/internal/manifest"
)

// mh09FeaturesPath finds a features path that is not a clean app-relative
// .yaml file (not manifest.yaml) or folder below the app folder. Unset is
// fine (features.yaml); whether the file or folder exists, and what the
// folder holds, is checked by pkg/features when it reads it.
func mh09FeaturesPath(in *input) []Finding {
	p := in.m.Features
	dir := strings.TrimSuffix(p, "/")
	var filename string
	if p == dir {
		filename = path.Base(p)
	}
	if p == "" || manifestCase(policy.CheckingMFV057, map[string]any{
		"path": dir, "clean": path.Clean(dir), "url": isURL(dir), "absolute": path.IsAbs(dir),
		"volume": len(dir) > 1 && dir[1] == ':', "backslash": strings.Contains(dir, "\\"),
		"filename": filename, "suffix": "ext" + path.Ext(filename),
	}) {
		return nil
	}
	return []Finding{{Path: "features", Message: "features " + quote(p) + " " + featuresPathProblem(p)}}
}
