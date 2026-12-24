//ff:func feature=opencli type=test control=sequence
//ff:what CodeInfos — 진단 목록과 생성물·사용처 일치
package opencli

import (
	"bytes"
	"os"
	"testing"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestCodeInfos(t *testing.T) {
	entries := CodeInfos()
	src, err := os.ReadFile("codes_gen.go")
	if err != nil || !bytes.Equal(src, diagnostic.GenerateCodes("opencli", entries)) {
		t.Fatal("stale codes_gen.go", err)
	}
	if errs := diagnostic.CheckCodeUse(entries, "."); len(errs) > 0 {
		t.Fatal(errs)
	}
}
