package hurl

import _ "embed"

// Grammar is the Korean grammar guide for writing yongol Hurl tests
// (GRAMMAR.md): file layout, the Hurl 6.0.0 syntax yongol tests use, the
// rest of the syntax the parser accepts, and common mistakes. The yongl
// CLI prints it for "yongl hurl grammar".
//
//go:embed GRAMMAR.md
var Grammar string
