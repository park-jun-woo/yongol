//ff:func feature=tangdown type=test control=sequence
//ff:what execKeyNames — 인자 이름·맥락 인자 키(2단계 포함)·출력 키(2단계 포함)·출력 이름을 소스 순서로, 리터럴 값과 출력 없음은 빼고 낸다
package tangdown

import (
	"slices"
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"
)

func TestExecKeyNames(t *testing.T) {
	e := ast.Exec{Args: []ast.DoArg{
		{Name: "id", Kind: ast.CtxArg, Value: "request", Sub: "id"},
		{Name: "result", Kind: ast.CtxArg, Value: "judgments", Sub: "F1"},
		{Name: "all", Kind: ast.CtxArg, Value: "jobs"},
		{Name: "s", Kind: ast.StringArg, Value: "Lit"},
		{Name: "n", Kind: ast.NumberArg, Value: "1"},
	}}
	want := []string{"id", "request", "id", "result", "judgments", "all", "jobs", "s", "n"}
	if got := execKeyNames(e); !slices.Equal(got, want) {
		t.Errorf("no output: %q, want %q", got, want)
	}
	e.Outputs = []ast.DoOutput{{Key: "pay", Name: "receipt"}}
	want = append(want, "pay", "receipt")
	if got := execKeyNames(e); !slices.Equal(got, want) {
		t.Errorf("output: %q, want %q", got, want)
	}
	e = ast.Exec{Outputs: []ast.DoOutput{{Key: "user", Sub: "token", Name: "token"}}}
	if got := execKeyNames(e); !slices.Equal(got, []string{"user", "token", "token"}) {
		t.Errorf("two-step output: %q", got)
	}
}
