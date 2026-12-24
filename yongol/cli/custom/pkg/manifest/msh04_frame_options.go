//ff:func feature=manifest type=rule control=sequence
//ff:what msh04FrameOptions — x_frame_options가 DENY/SAMEORIGIN이 아니다
package manifest

import policy "github.com/park-jun-woo/yongol/pkg/manifest/internal/manifest"

// msh04FrameOptions finds an x_frame_options that is not DENY or SAMEORIGIN.
func msh04FrameOptions(in *input) []Finding {
	sh := in.m.Backend.SecurityHeaders
	if sh == nil || !manifestCase(policy.CheckingMFV039, map[string]any{"frameOptions": sh.XFrameOptions}) {
		return nil
	}
	return []Finding{{Path: "backend.security_headers.x_frame_options", Message: "x_frame_options " + quote(sh.XFrameOptions) + " must be DENY or SAMEORIGIN"}}
}
