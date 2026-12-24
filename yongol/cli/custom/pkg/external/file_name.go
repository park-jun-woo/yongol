//ff:func feature=external type=util control=sequence
//ff:what fileName — do 파일 이름: 함수 이름을 snake_case로(GetStatus → get_status.go), 끝 낱말이 빌드 조건이면 _op를 붙인다
package external

import "strings"

// fileName is the file of the do name: name in snake_case, .go appended
// (GetStatus → get_status.go). When the last word would make the go tool
// read the file as a test or for one platform only (buildSuffixes), _op
// comes before .go (RunTest → run_test_op.go).
func fileName(name string) string {
	snake := strings.ReplaceAll(kebabName(name), "-", "_")
	words := strings.Split(snake, "_")
	if buildSuffixes[words[len(words)-1]] && len(words) > 1 {
		snake += "_op"
	}
	return snake + ".go"
}
