//ff:type feature=cli type=model
//ff:what checkOptions — check 명령의 선택 사항(--json, --tailwind)
package cli

// checkOptions are the flags of `yongl <ssot> check`.
type checkOptions struct {
	JSON     bool   // print a JSON array instead of lines
	Tailwind string // Tailwind v4 CLI for style (--tailwind or YONGOL_TAILWIND_CLI); "" skips the build (CSL-007)
}
