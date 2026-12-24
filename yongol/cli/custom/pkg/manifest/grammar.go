package manifest

import _ "embed"

// Grammar is GRAMMAR.md: the grammar of manifest.yaml for writing it from
// scratch (location, every key, value forms, defaults, common mistakes).
// `yongl manifest grammar` prints it.
//
//go:embed GRAMMAR.md
var Grammar string
