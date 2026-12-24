//ff:func feature=openapi type=test control=iteration dimension=1
//ff:what 결정성 — 오류가 많은 문서를 여러 번 파싱해도 진단이 바이트까지 같고 정렬되어 있다
package openapi

import (
	"cmp"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestDeterministic(t *testing.T) {
	src := strings.NewReplacer(
		"      operationId: GetUser", "      operationID: GetUser\n      x-yongol-z: 1\n      x-yongol-a: 1",
		"            type: integer", "            type: intger",
		"          type: string", "          type: strin\n          x-yongol-q: 1",
		"  title: t", "  title: t\n  x-yongol-info: 1",
	).Replace(validDoc)
	_, first := Parse("api.yaml", []byte(src))
	if len(first) < 6 {
		t.Fatalf("expected many diagnostics, got %v", first)
	}
	if !slices.IsSortedFunc(first, func(a, b diagnostic.Diagnostic) int {
		return cmp.Or(diagnostic.Compare(a, b), strings.Compare(a.Message, b.Message))
	}) {
		t.Errorf("not sorted: %v", first)
	}
	for i := 0; i < 20; i++ {
		_, again := Parse("api.yaml", []byte(src))
		if fmt.Sprint(again) != fmt.Sprint(first) {
			t.Fatalf("run %d differs:\n%v\n%v", i, again, first)
		}
	}
}
