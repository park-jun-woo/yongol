//ff:func feature=cli type=test control=sequence
//ff:what printExplain — 모든 칸이 있으면 전부, 은퇴 표시, 빈 칸은 생략하고 문법서 안내로 끝난다(yongl 자체 코드는 도움말 안내)
package cli

import (
	"bytes"
	"testing"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestPrintExplain(t *testing.T) {
	s := &ssot{Name: "features", Grammar: "g"}
	var b bytes.Buffer
	printExplain(&b, s, diagnostic.CodeInfo{Code: "FTP-002", Level: diagnostic.LevelCheck, Summary: "YAML syntax error", Legacy: "FT-P02",
		Explain: "The parser stops.\n", Example: diagnostic.Example{Bad: "a: [\n", Good: "a: []\n"}, Fix: "Close it."})
	want := "FTP-002 [check] features\n\nSummary:\n  YAML syntax error\n\nLegacy:\n  FT-P02\n\nExplanation:\n  The parser stops.\n\nExample (reports FTP-002):\n  a: [\n\nFixed:\n  a: []\n\nFix:\n  Close it.\n\nGrammar: yongl features grammar\n"
	if b.String() != want {
		t.Errorf("got %q", b.String())
	}
	b.Reset()
	printExplain(&b, s, diagnostic.CodeInfo{Code: "FTL-009", Level: diagnostic.LevelLint, Retired: true})
	if want := "FTL-009 [lint] features\n\nRetired: the number is kept and never reused; nothing reports it now.\n\nGrammar: yongl features grammar\n"; b.String() != want {
		t.Errorf("retired: %q", b.String())
	}
	b.Reset()
	printExplain(&b, &cli, diagnostic.CodeInfo{Code: "YGC-001", Level: diagnostic.LevelCheck, Summary: "unknown SSOT or command"})
	if want := "YGC-001 [check] yongl\n\nSummary:\n  unknown SSOT or command\n\nHelp: yongl help\n"; b.String() != want {
		t.Errorf("yongl itself: %q", b.String())
	}
}
