//go:build ignore

// 지울 파일: tangdown 오류 문자열("path:line: message")을 자르지 않고 diag.FromError로 코드·줄·열을 받는다(2026-12-05 TANGDOWN 패키지 이행). 사용자 허가를 받아 저장소에서 뺀다.

//ff:func feature=tangdown type=util control=iteration dimension=1
//ff:what errorTexts — 묶인 tangdown 오류를 낱개 문장 목록으로 편다(errors.Join, 줄바꿈 묶음 모두)
package tangdown

import "strings"

// errorTexts flattens err into its single diagnostics. codec/ko joins them
// with errors.Join (Unwrap() []error); validate joins them into one error
// whose text has one diagnostic per line. Empty lines are dropped.
func errorTexts(err error) []string {
	if j, ok := err.(interface{ Unwrap() []error }); ok {
		var out []string
		for _, e := range j.Unwrap() {
			out = append(out, errorTexts(e)...)
		}
		return out
	}
	var out []string
	for _, line := range strings.Split(err.Error(), "\n") {
		if strings.TrimSpace(line) != "" {
			out = append(out, line)
		}
	}
	return out
}
