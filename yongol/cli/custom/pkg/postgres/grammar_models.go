package postgres

import _ "embed"

// GrammarModels is the Models SSOT grammar (GRAMMAR_MODELS.md, Korean):
// where the sqlc query files go, the name comment, parameters, accepted
// statements and common mistakes. `yongl models grammar` prints it.
//
//go:embed GRAMMAR_MODELS.md
var GrammarModels string
