//ff:func feature=openapi type=rule control=iteration dimension=1
//ff:what observeRoutes — 문서 최상위 x-yongol-observe가 비었거나, 항목의 꼴이 틀리거나, 메서드·경로가 겹치거나, paths의 경로와 부딪치면 OAV-002
package openapi

import (
	"fmt"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// observeRoutes checks the value of the root extension x-yongol-observe: a
// list with at least one item, each a route observeItemProblem accepts, no
// method and path twice, and no path that a path of the document covers,
// whatever its methods. Each bad item is reported once, at the extension
// key; the message names the item by its index.
func observeRoutes(path string, t *openapi3.T) []diagnostic.Diagnostic {
	v, declared := t.Extensions[observeKey]
	if !declared {
		return nil
	}
	pos := originPos(path, t.Origin)
	if t.Origin != nil {
		if l, ok := t.Origin.Fields.Lookup(observeKey); ok {
			pos = PosOf(&l)
		}
	}
	bad := diagnostic.Diagnostic{
		Pos: pos, Phase: diagnostic.PhaseValidate, Level: diagnostic.LevelCheck, Code: CodeUnknownExtension,
		Message: observeKey + " must be a list with at least one route",
		Advice:  "Write each route as {method: GET, path: /, kind: http, auth: session} and leave out the ones paths declares, or remove the key",
	}
	items, _ := v.([]any)
	if len(items) == 0 {
		return []diagnostic.Diagnostic{bad}
	}
	var diags []diagnostic.Diagnostic
	keys := pathKeys(t)
	seen := map[string]int{}
	for i, item := range items {
		msg := observeItemProblem(item)
		if msg == "" {
			msg = observeConflict(item.(map[string]any), i, seen, keys)
		}
		if msg == "" {
			continue
		}
		bad.Message = fmt.Sprintf("%s[%d] %s", observeKey, i, msg)
		diags = append(diags, bad)
	}
	return diags
}
