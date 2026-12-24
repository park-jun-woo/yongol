package features

import _ "embed"

// Grammar is GRAMMAR.md: how to write features.yaml (and what .yongol is),
// for an agent writing the spec from scratch. The yongl CLI prints it.
//
//go:embed GRAMMAR.md
var Grammar string
