//ff:func feature=cli type=test control=iteration dimension=1
//ff:what TestCheckAsyncRuleReads — 메시지에 없는 request 키를 규칙 인자의 안쪽, 사안에 바로 적은 인자, 닿는 문서의 규칙에서 읽어도 AATGV-002. 그 업무가 판정하지 않는 사안의 것은 알리지 않는다
package cli

import (
	"strings"
	"testing"

	"github.com/park-jun-woo/yongol/pkg/yongol"
)

func TestCheckAsyncRuleReads(t *testing.T) {
	const (
		join   = "relay/services/room/Join.md"
		see    = "- `비교` 는 `tangstd/expression` 에서 참조한다\n"
		rule   = "\n## tangdown:규칙\n- `맞음` 은 {value: \"a\", list: [VALUE]} 을 기준으로 하는 `비교`.`IsIn` 쓰는 규칙이다\n"
		cases  = "\n## tangdown:사안\n- `확인` 의 경우에\n  1. `맞음` 은 일반 규칙이다\n"
		inline = "\n## tangdown:사안\n- `확인` 의 경우에\n  1. `맞음` 은 {value: VALUE, target: \"a\"} 을 기준으로 하는 `비교`.`Equals` 쓰는 일반 규칙이다\n"
		other  = "\n- `남의 것` 의 경우에\n  1. `다름` 은 {value: 맥락[\"request\"][\"nope\"], target: \"a\"} 을 기준으로 하는 `비교`.`Equals` 쓰는 일반 규칙이다\n"
		head   = "# 판정\n\n## tangdown:주제\n- 이 문서는 `room` 의 `cases` 이다\n\n## tangdown:참조\n"
		good   = `맥락["request"]["room-name"]`
		bad    = `맥락["request"]["nope"]`
	)
	for _, c := range []struct{ name, own, shared, value, want string }{
		{"nested rule argument", see + rule + cases, "", bad, "AATGV-002"},
		{"nested rule argument the message has", see + rule + cases, "", good, ""},
		{"argument on the node", see + inline, "", bad, "AATGV-002"},
		{"rule of a reached document", "", head + see + rule + cases, bad, "AATGV-002"},
		{"rule of a reached document the message has", "", head + see + rule + cases, good, ""},
		{"case of another operation", "", head + see + rule + cases + other, good, "YGL-006"},
	} {
		specs := editedSpecs(t, asyncSpecs, []string{join, "에서 참조한다\n", "에서 참조한다\n" + strings.ReplaceAll(c.own, "VALUE", c.value), join, "  1. {room-name", "  1. `확인` 이면 {room-name"})
		if c.shared != "" {
			specs["relay/services/room/cases.md"] = strings.ReplaceAll(c.shared, "VALUE", c.value)
		}
		ds := checkAll(yongol.ParseAll(writeTree(t, specs)), "")
		if codesText(ds) != c.want {
			t.Errorf("%s: want %q, got %v", c.name, c.want, ds)
		}
	}
}
