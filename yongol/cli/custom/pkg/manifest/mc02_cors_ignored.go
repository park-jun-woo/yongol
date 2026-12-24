//ff:func feature=manifest type=rule control=sequence
//ff:what mc02CORSIgnored — backend.cors에 설정이 있는데 enabled가 없어 생성기가 블록을 버린다
package manifest

import policy "github.com/park-jun-woo/yongol/pkg/manifest/internal/manifest"

// mc02CORSIgnored finds a backend.cors block with settings but no enabled
// key. An explicit enabled: false is deliberate and not reported.
func mc02CORSIgnored(in *input) []Finding {
	c := in.m.Backend.CORS
	if c == nil || !manifestCase(policy.CheckingMFL011, map[string]any{"configured": mcHasSettings(c), "enabledWritten": c.Enabled != nil}) {
		return nil
	}
	return []Finding{{Path: "backend.cors", Message: "backend.cors has settings but is not enabled, so the generator drops the block; set enabled: true"}}
}
