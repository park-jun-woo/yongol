//ff:func feature=manifest type=rule control=selection
//ff:what mfe05OpenCLI — OpenCLI의 프런트엔드 생성을 지원하기 전까지 enabled: true를 막는다(OpenAPI가 없는 프로젝트도 같다)
package manifest

import policy "github.com/park-jun-woo/yongol/pkg/manifest/internal/manifest"

func mfe05OpenCLI(in *input) []Finding {
	f := in.m.Frontend
	if f != nil && manifestCase(policy.CheckingMFV076, map[string]any{"controllers": in.e.Controllers, "enabled": boolOr(f.Enabled, false)}) {
		return []Finding{{Path: "frontend.enabled", Message: "OpenCLI does not yet support frontend generation, set frontend.enabled to false"}}
	}
	return nil
}
