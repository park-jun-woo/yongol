//ff:func feature=manifest type=rule control=selection
//ff:what mh10TangdownLocale — backend.tangdown(TANGDOWN 문서 표면 언어)이 없거나 ko·en이 아니다
package manifest

import policy "github.com/park-jun-woo/yongol/pkg/manifest/internal/manifest"

// mh10TangdownLocale finds a backend.tangdown that is unwritten or names a
// surface language yongol does not parse TANGDOWN in. Only ko and en are
// known; the language is never guessed from the documents.
func mh10TangdownLocale(in *input) []Finding {
	if !manifestCase(policy.CheckingMFV060, map[string]any{"locale": in.m.Backend.Tangdown}) {
		return nil
	}
	if in.m.Backend.Tangdown == "" {
		return []Finding{{Path: "backend.tangdown", Message: "backend.tangdown is not written; write ko or en, the language of the TANGDOWN documents under services/"}}
	}
	return []Finding{{Path: "backend.tangdown", Message: "backend.tangdown " + quote(in.m.Backend.Tangdown) + " is not \"ko\" or \"en\""}}
}
