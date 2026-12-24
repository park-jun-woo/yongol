//ff:func feature=manifest type=rule control=iteration dimension=1
//ff:what usesCookies — 전송 모드 목록으로 두 쿠키 면제 사안을 판정한다
package manifest

import policy "github.com/park-jun-woo/yongol/pkg/manifest/internal/manifest"

func usesCookies(ts []Transport) (cookie, noCookie bool) {
	modes := make([]string, len(ts))
	for i, t := range ts {
		modes[i] = t.Mode
	}
	observations := map[string]any{"modes": modes}
	return manifestCase(policy.CheckingXCOOKIE, observations), manifestCase(policy.CheckingXNOCOOKIE, observations)
}
