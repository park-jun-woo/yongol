//ff:func feature=cli type=test control=iteration dimension=1
//ff:what TestUsageErr — 인자 누락과 없는 명세는 YGC 진단으로 반환한다
package cli

import (
	"errors"
	"strings"
	"testing"

	service "github.com/tangine/tangstd/go/pkg/errors"
	"github.com/tangine/tangine/go/pkg/tangine"
)

func TestUsageErr(t *testing.T) {
	ctx := tangine.NewContext()
	for _, tc := range []struct {
		err  error
		code string
	}{
		{InspectGeneration(ctx, nil), CodeArguments},
		{CheckProject(ctx, nil), CodeArguments},
		{Import(ctx, nil), CodeArguments},
		{Explain(ctx, tangine.Backing{tangine.InSpec{Name: "args", Value: []any{"invalid"}}}), CodeUnknownCode},
		{Help(ctx, tangine.Backing{tangine.InSpec{Name: "name", Value: "unknown"}}), CodeUnknownCommand},
	} {
		var se *service.ServiceError
		if !errors.As(tc.err, &se) || se.Code != "bad_request" || !strings.Contains(se.Message, tc.code) {
			t.Errorf("want %s: %v", tc.code, tc.err)
		}
	}
}
