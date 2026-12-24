package hurl

import "regexp"

// countedRepetition matches a counted repetition at the start of a string:
// "{n}", "{n,}" or "{n,m}", spaces allowed inside as the Rust regex crate
// allows them.
var countedRepetition = regexp.MustCompile(`^\{\s*[0-9]+\s*(,\s*[0-9]*\s*)?\}`)
