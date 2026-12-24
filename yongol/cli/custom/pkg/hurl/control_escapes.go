package hurl

// controlEscapes maps the letter of a control-character escape (\b, \f,
// \n, \r, \t) to the character.
var controlEscapes = map[rune]rune{'b': '\b', 'f': '\f', 'n': '\n', 'r': '\r', 't': '\t'}
