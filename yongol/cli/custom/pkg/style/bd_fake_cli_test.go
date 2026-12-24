//ff:func feature=style type=test-helper control=sequence
//ff:what bdFakeCLI — Node 없이 Tailwind CLI 흉내를 내는 셸 스크립트를 임시 폴더에 만든다(fail 함수로 색 섞인 오류)
package style

import (
	"os"
	"path/filepath"
	"testing"
)

// bdFakeCLI writes an executable sh script standing in for the Tailwind
// CLI. $in is the -i argument; fail prints an error the way Tailwind v4
// does (ANSI colors, box drawing) and exits 1. body runs after the
// argument scan; the script exits 0 when body does not fail.
func bdFakeCLI(t *testing.T, body string) string {
	t.Helper()
	script := "#!/bin/sh\n" +
		"in=\n" +
		"while [ $# -gt 0 ]; do\n" +
		"\tif [ \"$1\" = -i ]; then in=$2; fi\n" +
		"\tshift\n" +
		"done\n" +
		"fail() {\n" +
		"\tprintf '\u2248 tailwindcss v4.3.5\\n\\n\\033[31mError:\\033[39m\\n\\033[2m\u250c\\033[22m\\n\\033[2m\u2502\\033[22m Error: %s\\n\\033[2m\u2514\\033[22m\\n' \"$1\"\n" +
		"\texit 1\n" +
		"}\n" +
		body + "\n" +
		"exit 0\n"
	path := filepath.Join(t.TempDir(), "tailwindcss")
	if err := os.WriteFile(path, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	return path
}
