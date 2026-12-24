//ff:func feature=openapi type=parser control=iteration dimension=1
//ff:what extensionWalker.checkExtensions — 구조체의 x-yongol* 확장 중 모르거나 자리가 틀린 것을 진단한다
package openapi

import (
	"reflect"

	policy "github.com/park-jun-woo/yongol/pkg/openapi/internal/openapi"
	"github.com/tangine/tangine/go/pkg/tangine"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// checkExtensions reports each x-yongol* key of the struct's Extensions
// that is unknown or not allowed on this element type, at the key's own
// position when recorded, else at the element.
func (w *extensionWalker) checkExtensions(v reflect.Value) {
	f := v.FieldByName("Extensions")
	if !f.IsValid() || !f.CanInterface() {
		return
	}
	ext, _ := f.Interface().(map[string]any)
	owner := v.Type().Name()
	for key := range ext {
		ctx := tangine.NewContext()
		ctx.Set("key", key)
		ctx.Set("owner", owner)
		ctx.Set("registered", w.known[key])
		if score, _ := policy.CheckingOAV002(ctx, nil); score <= 0 {
			continue
		}
		w.diags = append(w.diags, diagnostic.Diagnostic{Pos: w.keyPos(structOrigin(v), key), Phase: diagnostic.PhaseValidate, Level: diagnostic.LevelCheck, Code: CodeUnknownExtension, Message: extensionMessage(key, owner, w.known[key])})
	}
}
