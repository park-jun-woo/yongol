//ff:type feature=csst type=model
//ff:what input — 규칙이 읽는 두 SSOT를 펼친 것(앱 시트 토큰·컴포넌트 클래스, STML class 이름, 컴포넌트 구현 글, 읽은 사이트 수)
package csst

import "github.com/park-jun-woo/yongol/pkg/style"

// input is what the rules read: the @theme tokens and the component
// classes of the app's sheet in sheet order, every class="…" name of
// every page and layout in app, file and document order, the text of
// every site component
// implementation and shared module (components/<name>.tsx,
// components/_<name>.ts(x)) in app and path order, and how many non-nil
// sites were read.
type input struct {
	Tokens     []style.Token
	Components []style.Component
	Uses       []classUse
	Sources    []string
	Sites      int
}
