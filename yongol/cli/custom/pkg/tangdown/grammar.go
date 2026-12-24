package tangdown

import _ "embed"

// Grammar is GRAMMAR.md: how to write the TANGDOWN documents under
// specs/services (resource and flow documents, the Korean surface the
// yongol profile allows), for an agent writing them from scratch. The
// yongl CLI prints it.
//
//go:embed GRAMMAR.md
var Grammar string
