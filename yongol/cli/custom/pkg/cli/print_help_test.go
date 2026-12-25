//ff:func feature=cli type=test control=iteration dimension=1
//ff:what printHelp — 아홉 SSOT 이름과 명령·종료 코드 안내, yongl check의 교차 검사와 --tailwind 안내, 문법 안내가 모두 나온다
package cli

import (
	"bytes"
	"strings"
	"testing"
)

func TestPrintHelp(t *testing.T) {
	var b bytes.Buffer
	printHelp(&b)
	for _, want := range []string{"yongl check [--json] PATH", "yongl <SSOT> check", "yongl <SSOT> codes", "yongl explain <CODE>", "yongl import OPENAPI OUT", "yongl audit SPECS ROOT --out FILE", "종료 코드", "  models    dbs/<DB>/models/", "SSOT 짝마다 교차 검사", "--tailwind CLI", "$" + tailwindEnv, "x-yongol-observe", "json.RawMessage", "Hub.ServeBearerRelay", "x-yongol-stdin", "1 MiB", "옵션 default", "same-origin", "yongl explain TGV-027"} {
		if !strings.Contains(b.String(), want) {
			t.Errorf("missing %q", want)
		}
	}
	for _, s := range ssots {
		if !strings.Contains(b.String(), "  "+s.Name+" ") {
			t.Errorf("missing %s", s.Name)
		}
	}
}
