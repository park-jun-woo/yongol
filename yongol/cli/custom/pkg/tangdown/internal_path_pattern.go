package tangdown

import "regexp"

// internalPathPattern is a user code reference path internal/<path>: one
// or more steps after internal/, each a folder name tangdown pkg/custom accepts
// under specs/internal (an ASCII letter or digit, then letters, digits,
// _, . or -, not ending with a dot).
var internalPathPattern = regexp.MustCompile(`^internal(/[A-Za-z0-9]([A-Za-z0-9_.-]*[A-Za-z0-9_-])?)+$`)
