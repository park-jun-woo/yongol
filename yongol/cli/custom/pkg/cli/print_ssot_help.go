//ff:func feature=cli type=command control=sequence
//ff:what printSSOTHelp — SSOT 하나의 명령 사용법(하위 명령, PATH, 선택 사항)과 문법서 안내
package cli

import (
	"fmt"
	"io"
)

// printSSOTHelp prints the commands of one SSOT, what PATH may be and the
// options, and points to the grammar.
func printSSOTHelp(w io.Writer, s *ssot) {
	fmt.Fprintf(w, "yongl %s — %s\n\n", s.Name, s.Title)
	fmt.Fprintf(w, "사용법:\n  yongl %s check [선택 사항] PATH\n  yongl %s grammar\n  yongl %s codes\n  yongl %s help\n\n", s.Name, s.Name, s.Name, s.Name)
	fmt.Fprintf(w, "PATH: %s\n\n", s.Path)
	fmt.Fprint(w, "선택 사항(PATH 앞뒤 어디든):\n  --json            진단을 JSON 배열로\n")
	if s.Tailwind {
		fmt.Fprintf(w, "  --tailwind CLI    Tailwind CSS v4 CLI로 시트를 빌드해 @apply 유틸리티를 확인(기본 $%s, 없으면 CSL-007)\n", tailwindEnv)
	}
	fmt.Fprintf(w, "\n출력: 진단마다 한 줄(file:line:col: CODE [level]: message), 그 아래 두 칸 들여 \"  fix: 고치는 법\"(진단의 제안, 없으면 그 코드의 고치는 법)과 근거마다 \"  basis: …\", 끝에 요약 \"check n, lint m\". --json은 advice 키에 같은 고치는 법.\n")
	fmt.Fprintf(w, "종료 코드: 0 check 진단 없음, 1 check 진단 있음, 2 사용법 오류.\n")
	fmt.Fprintf(w, "코드 뜻은 yongl explain <CODE>. 문법은 yongl %s grammar\n", s.Name)
}
