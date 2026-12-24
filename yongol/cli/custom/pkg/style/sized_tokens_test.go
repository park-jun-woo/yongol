//ff:func feature=style type=test control=iteration dimension=1
//ff:what sizedTokens — 크기 이름이고 픽셀로 바뀌는 토큰만 남겨 크기 순(같은 순위는 원래 순서)으로 정렬한다
package style

import (
	"fmt"
	"testing"
)

func TestSizedTokens(t *testing.T) {
	tokens := []Token{
		{Name: "--x-lg", Key: "lg", Value: "64rem"},
		{Name: "--x-sm", Key: "sm", Value: "640px"},
		{Name: "--x-huge", Key: "huge", Value: "1px"},
		{Name: "--x-xl", Key: "xl", Value: "auto"},
		{Name: "--x-2xl", Key: "2xl", Value: "10em"},
		{Name: "--x-base", Key: "base", Value: "1rem"},
		{Name: "--x-md", Key: "md", Value: "2rem"},
	}
	got := sizedTokens(tokens)
	var names []string
	for _, s := range got {
		names = append(names, fmt.Sprintf("%s=%d/%g", s.Name, s.rank, s.px))
	}
	want := "[--x-sm=3/640 --x-base=4/16 --x-md=4/32 --x-lg=5/1024]"
	if fmt.Sprint(names) != want {
		t.Errorf("sizedTokens = %v, want %s", names, want)
	}
	if len(sizedTokens(nil)) != 0 {
		t.Errorf("sizedTokens(nil) not empty")
	}
}
