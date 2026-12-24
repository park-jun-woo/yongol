//ff:func feature=style type=rule control=sequence
//ff:what lowContrast — 명암비와 글자 측정값, 변형을 CSL-004에 전달한다
package style

import policy "github.com/park-jun-woo/yongol/pkg/style/internal/style"

func lowContrast(ctx string, ratio, px, weight float64) bool {
	return judge(policy.CheckingCSL004, map[string]any{
		"context": ctx, "ratio": ratio, "px": px, "weight": weight,
	})
}
