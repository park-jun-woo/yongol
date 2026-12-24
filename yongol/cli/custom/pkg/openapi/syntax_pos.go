//ff:func feature=openapi type=parser control=sequence
//ff:what syntaxPos — YAML 오류 문구의 줄 번호와 JSON 포인터로 위치를 정한다
package openapi

import (
	"regexp"
	"strconv"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

var (
	reLine    = regexp.MustCompile(`line (\d+)`)
	rePointer = regexp.MustCompile(` in (/\S*)$`)
)

// syntaxPos places a YAML error. The message's "line N" gives the line;
// when it ends with " in /json/pointer" (a value of the wrong type) and
// the pointer resolves in the source, the key's line and column are used
// instead (yaml's character column; Parse converts it to bytes). yaml
// gives no column for syntax errors, so Col stays 0 then.
func syntaxPos(path string, data []byte, msg string) diagnostic.Pos {
	p := diagnostic.Pos{File: path}
	if m := reLine.FindStringSubmatch(msg); m != nil {
		p.Line, _ = strconv.Atoi(m[1])
	}
	if m := rePointer.FindStringSubmatch(msg); m != nil {
		if k := pointerKey(yamlRoot(data), m[1]); k != nil {
			p.Line, p.Col = k.Line, k.Column
		}
	}
	return p
}
