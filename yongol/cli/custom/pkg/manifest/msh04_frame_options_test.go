//ff:func feature=manifest type=test control=sequence
//ff:what msh04FrameOptions — DENY/SAMEORIGIN과 빈 값은 통과, 다른 값은 x_frame_options에서 걸린다
package manifest

import "testing"

func TestMsh04FrameOptions(t *testing.T) {
	expectFindings(t, msh04FrameOptions(testInput(t, "kind: Project\n")))
	expectFindings(t, msh04FrameOptions(testInput(t, "backend:\n  security_headers: {}\n")))
	expectFindings(t, msh04FrameOptions(testInput(t, "backend:\n  security_headers:\n    x_frame_options: SAMEORIGIN\n")))
	expectFindings(t, msh04FrameOptions(testInput(t, "backend:\n  security_headers:\n    x_frame_options: ALLOW-FROM\n")), "backend.security_headers.x_frame_options")
}
