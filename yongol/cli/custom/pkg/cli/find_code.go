//ff:func feature=cli type=util control=iteration dimension=1
//ff:what findCode — 모든 SSOT, 교차 검사 패키지, 다음 TANGDOWN 엔진(TG), yongl 자체(YGC), 사용자 코드(TS)에서 코드를 찾는다(SSOT와 코드 설명, 없으면 nil)
package cli

import "github.com/tangine/tangstd/go/pkg/diagnostic"

// findCode returns the SSOT that owns code and its entry, then looks in
// the cross check packages (crosses), the TANGDOWN engine (engineCode), the
// codes of yongl itself (cli) and the user Go code (tsCode); nil when none
// has it.
func findCode(code string) (*ssot, diagnostic.CodeInfo) {
	for i := range ssots {
		if info, ok := lookupCode(&ssots[i], code); ok {
			return &ssots[i], info
		}
	}
	for i := range crosses {
		if info, ok := lookupCode(&crosses[i], code); ok {
			return &crosses[i], info
		}
	}
	for _, s := range []*ssot{&engineCode, &cli, &tsCode} {
		if info, ok := lookupCode(s, code); ok {
			return s, info
		}
	}
	return nil, diagnostic.CodeInfo{}
}
