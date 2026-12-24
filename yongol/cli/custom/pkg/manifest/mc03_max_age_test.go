//ff:func feature=manifest type=test control=sequence
//ff:what mc03MaxAge — 읽히는 duration은 통과, 정수·음수·잘못된 값은 백엔드·app max_age에서 걸린다
package manifest

import "testing"

func TestMc03MaxAge(t *testing.T) {
	expectFindings(t, mc03MaxAge(testInput(t, "kind: Project\n")))
	expectFindings(t, mc03MaxAge(testInput(t, "backend:\n  cors:\n    max_age: 12h\n")))
	expectFindings(t, mc03MaxAge(testInput(t, "backend:\n  cors:\n    enabled: true\n")))
	bad := "backend:\n  cors:\n    max_age: \"600\"\n" +
		"web:\n  cors:\n    max_age: -1h\nnone:\nok:\n  cors:\n    max_age: 1m\n"
	expectFindings(t, mc03MaxAge(testInput(t, bad)), "backend.cors.max_age", "web.cors.max_age")
}
