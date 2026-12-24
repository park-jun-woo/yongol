//ff:func feature=style type=test control=sequence
//ff:what scaleOrder — 큰 크기 이름의 값이 바로 작은 이름의 값보다 크지 않으면 보고하고, 비교 못 하는 단위와 같은 순위는 넘어간다
package style

import (
	"testing"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestScaleOrder(t *testing.T) {
	tokens := []Token{
		{Name: "--radius-sm", Key: "sm", Value: "2rem", Pos: diagnostic.Pos{Line: 2, Col: 3}},
		{Name: "--radius-md", Key: "md", Value: "32px", Pos: diagnostic.Pos{Line: 3, Col: 3}},
		{Name: "--radius-lg", Key: "lg", Value: "1rem", Pos: diagnostic.Pos{Line: 4, Col: 3}},
		{Name: "--radius-xl", Key: "xl", Value: "4em", Pos: diagnostic.Pos{Line: 5, Col: 3}},
		{Name: "--radius-2xl", Key: "2xl", Value: "100px", Pos: diagnostic.Pos{Line: 6, Col: 3}},
	}
	got := scaleOrder(tokens)
	expectFindings(t, got, "3:3", "4:3")
	if want := "--radius-md (32px) is not larger than --radius-sm (2rem)"; got[0].Message != want {
		t.Errorf("message = %q, want %q", got[0].Message, want)
	}
	if want := `give larger size names larger values: "md" < "lg"`; got[1].Advice != want {
		t.Errorf("advice = %q, want %q", got[1].Advice, want)
	}

	same := []Token{{Name: "--text-base", Key: "base", Value: "1rem"}, {Name: "--text-md", Key: "md", Value: "8px"}}
	if got := scaleOrder(same); len(got) != 0 {
		t.Errorf("equal ranks: %+v", got)
	}
}
