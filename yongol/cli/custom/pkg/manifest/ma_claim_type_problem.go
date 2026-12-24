//ff:func feature=manifest type=helper control=selection
//ff:what maClaimTypeProblem — 클레임 타입의 문제를 설명한다(문제가 없으면 빈 문자열)
package manifest

import policy "github.com/park-jun-woo/yongol/pkg/manifest/internal/manifest"

// maClaimTypeProblem describes what is wrong with a claim type, or "" if it is fine.
func maClaimTypeProblem(typ string) string {
	if !manifestCase(policy.CheckingMFV013, map[string]any{"claimType": typ}) {
		return ""
	}
	if typ == "" {
		return "type missing; write \"key:type\""
	}
	return "type " + quote(typ) + " must be one of string, int64, int32, bool, uuid, []string"
}
