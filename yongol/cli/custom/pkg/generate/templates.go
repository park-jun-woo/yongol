package generate

import "embed"

// templateFS holds the templates of the generated backend files
// (templates/*.tmpl, text/template): go.mod, main, middleware, the
// service bridges, the model dos and the convert helpers.
//
//go:embed templates/*.tmpl
var templateFS embed.FS
