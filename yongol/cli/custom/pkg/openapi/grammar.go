package openapi

import _ "embed"

// Grammar is GRAMMAR.md: how to write an OpenAPI file yongol reads (where
// it lives, the parts of OpenAPI 3.1.0 yongol uses, the x-yongol extensions,
// local $refs and common mistakes). `yongl openapi grammar` prints it.
//
//go:embed GRAMMAR.md
var Grammar string
