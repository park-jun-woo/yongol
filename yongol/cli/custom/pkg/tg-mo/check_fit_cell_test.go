//ff:func feature=tgmo type=test-helper control=sequence
//ff:what checkFitCell — fits 한 칸이 표와 같고, root는 거절·null은 맞음, 판정 칸은 encoding/json이 대표 Go 형에 대표 값을 받는가와 같은지
package tgmo

import (
	"encoding/json"
	"testing"

	policy "github.com/park-jun-woo/yongol/pkg/tg-mo/internal/tgmo"
	"github.com/tangine/tangine/go/pkg/tangine"
)

// checkFitCell checks fits(tk, vk) against fitTable, that a whole root
// is rejected and null fits, and, on a judged cell with a sample JSON
// value raw (has), that encoding/json unmarshals raw into newTarget()
// exactly when the cell fits: the generated convert.Fit does that.
func checkFitCell(t *testing.T, tk targetKind, vk valueKind, newTarget func() any, raw string, has bool) {
	t.Helper()
	fit, judged := fits(tk, vk)
	want, inRow := fitTable[tk][vk]
	ctx := tangine.NewContext()
	ctx.Set("typePair", string(tk)+"<-"+string(vk))
	ctx.Set("command", "one")
	ctx.Set("parameters", 1)
	ctx.Set("arguments", 1)
	ctx.Set("positional", 0)
	ctx.Set("parameterFound", true)
	score, _ := policy.CheckingTGMOV010(ctx, nil)
	if (score > 0) != (inRow && !want) {
		t.Errorf("TGMOV-010(%q, %q) = %v, table %v,%v", tk, vk, score, want, inRow)
	}
	if judged != inRow || (judged && fit != want) {
		t.Errorf("fits(%q, %q) = %v, %v; table %v, %v", tk, vk, fit, judged, want, inRow)
	}
	if vk == valueRoot && (fit || !judged) {
		t.Errorf("fits(%q, root) = %v, %v; want rejected", tk, fit, judged)
	}
	if vk == valueNull && (!fit || !judged) {
		t.Errorf("fits(%q, null) = %v, %v; want fits", tk, fit, judged)
	}
	if !judged || !has {
		return
	}
	if err := json.Unmarshal([]byte(raw), newTarget()); (err == nil) != fit {
		t.Errorf("fits(%q, %q) = %v but json.Unmarshal(%s) into %T: %v", tk, vk, fit, raw, newTarget(), err)
	}
}
