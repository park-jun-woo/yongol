// Code generated from codes.yaml by diagnostic.GenerateCodes. DO NOT EDIT.

package style

// Diagnostic codes, generated from codes.yaml: the single source of each
// code's summary, legacy names, explanation and examples (yongl <ssot> codes,
// yongl explain <code>). The level follows the kind letter (CodeLevel).
const (
	CodeRead         = "CSP-001" // the app's style.css (yongol/<app>/style.css) does not exist or cannot be read
	CodeSyntax       = "CSP-002" // style.css is not well-formed CSS: unclosed block, string or comment, unpaired } ) ], NUL, or @import without ;
	CodeStatement    = "CSP-003" // style.css has a top-level statement outside the subset (plain rule, @utility, @media, @keyframes, other @layer)
	CodeImport       = "CSP-004" // style.css @import is not one quoted path (has url(), media query, layer()/source() option or a block)
	CodeTheme        = "CSP-005" // style.css @theme has an option (inline, static, ...) or an item that is not a --name: value; declaration
	CodeSelector     = "CSP-006" // style.css component selector in @layer components is not exactly one class (.name)
	CodeComponent    = "CSP-007" // style.css component body in @layer components is not exactly one @apply (CSS property, nested rule, 2nd @apply)
	CodeVariant      = "CSP-008" // style.css @custom-variant is not one of the two official dark forms, or dark is declared twice
	CodeEmptyApply   = "CSP-009" // style.css component has an @apply that lists no utility
	CodeNotRead      = "CSP-010" // style.css found somewhere that is not the app's style.css (e.g. yongol/<app>/frontend/style.css), so it is not read
	CodeCSV001       = "CSV-001" // the app's style.css does not start with @import "tailwindcss" or also imports another file
	CodeCSV002       = "CSV-002" // style.css @theme token name is outside the Tailwind v4 namespaces, lacks a kebab-case key, or has an unread sub-property
	CodeCSV003       = "CSV-003" // style.css @theme token value does not fit its namespace (named color, unitless length, var(), theme(), ...)
	CodeCSV004       = "CSV-004" // style.css @theme declares the same token twice in one sheet
	CodeCSV005       = "CSV-005" // style.css @theme --breakpoint-* or --container-* tokens use more than one unit (px and rem mixed)
	CodeCSV006       = "CSV-006" // style.css @theme --breakpoint-* or --container-* values do not grow with the size names (xs < sm < md ...)
	CodeCSV007       = "CSV-007" // style.css component class name in @layer components is not lowercase kebab-case
	CodeCSV008       = "CSV-008" // style.css @layer components declares the same component class twice
	CodeCSV009       = "CSV-009" // style.css @apply uses an arbitrary value, property or variant (p-[13px], [color:red], [&>*]:)
	CodeBuildUtility = "CSV-010" // Tailwind CLI rejects a utility in a style.css @apply (unknown utility, variant or token)
	CodeBuildFailed  = "CSV-011" // Tailwind CLI build of style.css failed with an error that names no utility of @apply
	CodeBuildRun     = "CSV-012" // Tailwind CLI could not run on style.css: binary not found, timeout, or temporary directory failure
	CodeLegacy       = "CSL-001" // frontend DESIGN.md is present but no longer read (style.css replaces it)
	CodeCSL002       = "CSL-002" // style.css @theme radius, text, blur or spacing values do not grow with the size names (sm < md < lg)
	CodeCSL003       = "CSL-003" // style.css @apply lists the same utility twice in one component
	CodeCSL004       = "CSL-004" // style.css component's text-* on bg-* color tokens is below WCAG AA contrast (4.5:1, 3:1 for large text)
	CodeCSL005       = "CSL-005" // the app's style.css @theme does not reset --color-*, so the default Tailwind palette stays usable
	CodeCSL006       = "CSL-006" // style.css declares @custom-variant dark but no @apply utility has the dark: variant
	CodeBuildSkipped = "CSL-007" // no Tailwind CLI given (--tailwind or YONGOL_TAILWIND_CLI), so style.css @apply utilities were not verified
)
