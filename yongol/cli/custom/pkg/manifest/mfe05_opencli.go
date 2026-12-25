//ff:func feature=manifest type=rule control=selection
//ff:what mfe05OpenCLI — OpenAPI가 없는 프로젝트의 프런트엔드 생성을 막는다
package manifest

import policy "github.com/park-jun-woo/yongol/pkg/manifest/internal/manifest"

func mfe05OpenCLI(in *input) []Finding {
	f := in.m.Frontend
	if f != nil && manifestCase(policy.CheckingMFV076, map[string]any{"controllers": in.e.Controllers, "enabled": boolOr(f.Enabled, false)}) {
		return []Finding{{Path: "frontend.enabled", Message: "frontend.enabled: true requires openapi in backend.controller"}}
	}
	return nil
}
