//ff:func feature=cli type=command control=sequence
//ff:what printExplain — 코드 하나의 설명: 머리(코드, 수준, SSOT), 요약, 레거시, 설명, 잘못된 예·고친 예, 고치는 법, 문법서 안내(문법서 없는 yongl 자체 코드는 도움말 안내)
package cli

import (
	"fmt"
	"io"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// printExplain prints every written part of c; empty parts are left out.
func printExplain(w io.Writer, s *ssot, c diagnostic.CodeInfo) {
	fmt.Fprintf(w, "%s [%s] %s\n", c.Code, c.Level, s.Name)
	if c.Retired {
		fmt.Fprintln(w, "\nRetired: the number is kept and never reused; nothing reports it now.")
	}
	printSection(w, "Summary", c.Summary)
	printSection(w, "Legacy", c.Legacy)
	printSection(w, "Explanation", c.Explain)
	printSection(w, "Example (reports "+c.Code+")", c.Example.Bad)
	printSection(w, "Fixed", c.Example.Good)
	printSection(w, "Fix", c.Fix)
	if s.Grammar == "" {
		fmt.Fprintln(w, "\nHelp: yongl help")
		return
	}
	fmt.Fprintf(w, "\nGrammar: yongl %s grammar\n", s.Name)
}
