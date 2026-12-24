//ff:func feature=style type=util control=sequence
//ff:what cliBasis — 실패한 Tailwind CLI 실행의 오류 원문과 출력 전체(색 코드 뗌)를 진단 근거로
package style

import "strings"

// cliBasis keeps what a failed Tailwind CLI run said, so the diagnostic
// built from it loses nothing: the error of the run (exit status, could
// not start, timeout) and the whole output with ANSI colors stripped. An
// empty output is left out.
func cliBasis(err error, out []byte) []string {
	basis := []string{err.Error()}
	if s := strings.TrimSpace(ansiRe.ReplaceAllString(string(out), "")); s != "" {
		basis = append(basis, s)
	}
	return basis
}
