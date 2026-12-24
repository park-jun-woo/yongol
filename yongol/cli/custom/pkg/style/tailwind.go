//ff:type feature=style type=model
//ff:what Tailwind — 공식 Tailwind v4 CLI 실행 설정(실행 파일, NODE_PATH, 제한 시간)
package style

import "time"

// Tailwind locates the official Tailwind CSS v4 CLI (@tailwindcss/cli) for
// Build. CLI empty skips the build with one CSL-007 lint.
type Tailwind struct {
	CLI      string        // tailwindcss executable, e.g. <dir>/node_modules/.bin/tailwindcss
	NodePath string        // node_modules holding the tailwindcss package; "" = the one above CLI's .bin
	Timeout  time.Duration // per CLI run; 0 = one minute
}
