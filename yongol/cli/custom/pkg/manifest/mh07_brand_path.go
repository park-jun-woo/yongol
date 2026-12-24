//ff:func feature=manifest type=rule control=iteration dimension=1
//ff:what mh07BrandPath — 로고·이미지 폴더 경로가 specs 안의 깨끗한 상대 경로가 아니다
package manifest

import policy "github.com/park-jun-woo/yongol/pkg/manifest/internal/manifest"

// mh07BrandPath finds brand paths (the logo, the images folder) that are
// URLs, absolute, use backslashes, leave the specs folder or are not in
// clean form.
func mh07BrandPath(in *input) []Finding {
	var out []Finding
	for _, a := range brandAssets(in.m.Metadata) {
		if a.Path == "" || manifestCase(policy.CheckingMFV054, brandObservations(a)) {
			continue
		}
		out = append(out, Finding{Path: a.Key, Message: a.Key + " " + quote(a.Path) + " " + brandPathProblem(a.Path)})
	}
	return out
}
