//ff:func feature=cli type=test control=sequence
//ff:what TestCheckProject — 프로젝트 검사와 단독 검사 결과는 TANGDOWN가 읽는 오류 수다
package cli

import (
	"testing"

	"github.com/tangine/tangine/go/pkg/tangine"
)

func TestCheckProject(t *testing.T) {
	ctx := tangine.NewContext()
	dir := writeTree(t, goodSpecs)
	ctx.Set("request", map[string]any{"paths": []any{dir}})
	ctx.Set("query", map[string]any{"json": true})
	b := tangine.Backing{
		tangine.InSpec{Name: "args", Path: []string{"request", "paths"}},
		tangine.InSpec{Name: "query", Path: []string{"query"}},
		tangine.OutSpec{Name: "checks", Path: []string{"reported"}},
	}
	if err := CheckProject(ctx, b); err != nil {
		t.Fatal(err)
	}
	if count, _ := ctx.Get("reported"); count != int64(0) {
		t.Fatalf("checks %v", count)
	}
	ctx.Set("request", map[string]any{"paths": []any{dir + "/missing"}})
	b = append(b, tangine.InSpec{Name: "name", Value: "manifest"})
	if err := CheckSSOT(ctx, b); err != nil {
		t.Fatal(err)
	}
	if count, _ := ctx.Get("reported"); count != int64(1) {
		t.Fatalf("checks %v", count)
	}
	if err := RejectCheck(ctx, nil); err == nil || err.Error() != "" {
		t.Errorf("check rejection %v", err)
	}
}
