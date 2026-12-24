//ff:type feature=style type=model
//ff:what Import — @import 하나(경로와 위치)
package style

import "github.com/tangine/tangstd/go/pkg/diagnostic"

// Import is one `@import "<path>";`. Path is the unquoted string:
// "tailwindcss" is the only import the app's sheet may have (CSV-001).
type Import struct {
	Path string
	Pos  diagnostic.Pos // the @import keyword
}
