//ff:func feature=manifest type=test control=sequence
//ff:what mc01WildcardCredentials — 백엔드·app cors의 * + credentials가 걸리고 enabled는 보지 않는다
package manifest

import "testing"

func TestMc01WildcardCredentials(t *testing.T) {
	expectFindings(t, mc01WildcardCredentials(testInput(t, "kind: Project\n")))
	ok := "backend:\n  cors:\n    allow_credentials: true\n    allow_origins: [https://a.example]\n"
	expectFindings(t, mc01WildcardCredentials(testInput(t, ok)))
	noCred := "backend:\n  cors:\n    allow_origins: ['*']\n"
	expectFindings(t, mc01WildcardCredentials(testInput(t, noCred)))
	bad := "backend:\n  cors:\n    enabled: false\n    allow_credentials: true\n    allow_origins: ['*']\n" +
		"web:\n  cors:\n    allow_credentials: true\n    allow_origins: [a, '*']\nnone:\nadmin:\n  cors:\n    allow_origins: [a]\n"
	expectFindings(t, mc01WildcardCredentials(testInput(t, bad)), "backend.cors.allow_origins", "web.cors.allow_origins")
}
