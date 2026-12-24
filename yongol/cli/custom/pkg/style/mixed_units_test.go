//ff:func feature=style type=test control=sequence
//ff:what mixedUnits — 첫 길이 토큰과 단위가 다른 토큰을 위치·메시지와 함께 보고하고 길이 아닌 값과 단위 없는 0은 건너뛴다
package style

import (
	"strings"
	"testing"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestMixedUnits(t *testing.T) {
	tokens := []Token{
		{Name: "--breakpoint-xs", Value: "auto", Pos: diagnostic.Pos{Line: 1, Col: 3}},
		{Name: "--breakpoint-sm", Value: "40rem", Pos: diagnostic.Pos{Line: 2, Col: 3}},
		{Name: "--breakpoint-md", Value: "48rem", Pos: diagnostic.Pos{Line: 3, Col: 3}},
		{Name: "--breakpoint-lg", Value: "1024px", Pos: diagnostic.Pos{Line: 4, Col: 3}},
		{Name: "--breakpoint-xl", Value: "0", Pos: diagnostic.Pos{Line: 5, Col: 3}},
	}
	got := mixedUnits(tokens)
	expectFindings(t, got, "4:3")
	if want := "--breakpoint-lg is in px but --breakpoint-sm is in rem"; got[0].Message != want {
		t.Errorf("message = %q, want %q", got[0].Message, want)
	}
	if !strings.Contains(got[0].Advice, "one unit") {
		t.Errorf("advice = %q", got[0].Advice)
	}
	if out := mixedUnits(tokens[:3]); len(out) != 0 {
		t.Errorf("same units: %+v", out)
	}
	if out := mixedUnits(nil); len(out) != 0 {
		t.Errorf("no tokens: %+v", out)
	}
}
