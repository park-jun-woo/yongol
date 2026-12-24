//ff:func feature=cli type=test control=iteration dimension=1
//ff:what TestTrioCheck — 세 계약의 명세와 그 변형(TLS와 인증서, 명령 없음, 메시지뿐)에 yongl check의 오류가 없다
package cli_test

import (
	"bytes"
	"strings"
	"testing"
)

func TestTrioCheck(t *testing.T) {
	for name, edits := range trioVariants {
		var stdout, stderr bytes.Buffer
		code := run(t, []string{"check", trioTree(t, edits...)}, &stdout, &stderr)
		if code != exitOK || !strings.Contains(stdout.String(), "check 0,") {
			t.Errorf("%s: exit %d\n%s%s", name, code, stdout.String(), stderr.String())
		}
	}
}
