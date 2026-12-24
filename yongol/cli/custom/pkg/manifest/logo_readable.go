//ff:func feature=manifest type=rule control=sequence
//ff:what logoReadable — 경로와 확장자를 함께 판정한 로고만 읽는다
package manifest

import policy "github.com/park-jun-woo/yongol/pkg/manifest/internal/manifest"

func logoReadable(p string) bool {
	return manifestCase(policy.CheckingBrandReadable, brandObservations(brandAsset{Key: "metadata.logo", Path: p}))
}
