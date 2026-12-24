package style

import _ "embed"

// Grammar is GRAMMAR.md: how to write style.css (file places, the Tailwind
// v4 subset, token namespaces and value forms, common mistakes), for the
// grammar command of the yongl CLI. Its ok code blocks are tested.
//
//go:embed GRAMMAR.md
var Grammar string
