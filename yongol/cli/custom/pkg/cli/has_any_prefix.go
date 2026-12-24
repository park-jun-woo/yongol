//ff:func feature=cli type=util control=sequence
//ff:what hasAnyPrefix — 진단 코드의 SSOT 접두사(codePrefix)가 접두사 중 하나와 정확히 같으면 참(교차 코드 FTOAV-001은 FT가 아니다)
package cli

import "slices"

// hasAnyPrefix reports whether the SSOT prefix of code (codePrefix: every
// letter before the kind letter) is exactly one of prefixes. A plain
// string prefix test would count the cross code FTOAV-001 as a Features
// (FT) code.
func hasAnyPrefix(code string, prefixes []string) bool {
	return slices.Contains(prefixes, codePrefix(code))
}
