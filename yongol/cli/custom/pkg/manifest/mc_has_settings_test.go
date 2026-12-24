//ff:func feature=manifest type=test control=iteration dimension=1
//ff:what mcHasSettings — 설정 필드마다 true가 되고 빈 블록은 false다
package manifest

import "testing"

func TestMcHasSettings(t *testing.T) {
	for _, f := range []string{"allow_origins: [a]", "allow_methods: [GET]", "allow_headers: [X]", "expose_headers: [X]", "allow_credentials: true", "max_age: 1h"} {
		in := testInput(t, "backend:\n  cors:\n    "+f+"\n")
		if !mcHasSettings(in.m.Backend.CORS) {
			t.Errorf("%s: want true", f)
		}
	}
	if mcHasSettings(testInput(t, "backend:\n  cors:\n    enabled: true\n").m.Backend.CORS) {
		t.Error("enabled only: want false")
	}
}
