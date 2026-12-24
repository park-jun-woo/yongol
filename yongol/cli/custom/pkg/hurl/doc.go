// Package parser reads Hurl files into the pkg/hurl model.
//
// The parser is a Go port of the parser in hurl_core 6.0.0
// (https://github.com/Orange-OpenSource/hurl, packages/hurl_core/src/parser),
// Copyright (C) 2024 Orange, licensed under the Apache License, Version 2.0
// (http://www.apache.org/licenses/LICENSE-2.0). The grammar, the error
// kinds and messages, and the recovery rules follow that code. Changes from
// it: positions use byte columns; XML bodies are checked with encoding/xml
// instead of libxml; regular expressions are checked with Go's regexp; text
// that Hurl 6.0.0 accepts but ignores is reported as HUP-003.
//
// Besides the parse codes (HUP-*) it reports two lints of the Hurl files
// alone: a tests directory without .hurl files (HUL-001, ParseDir) and a
// capture the rest of its file never reads (HUL-002, Parse). The
// diagnostic codes and their old names are listed in codes.yaml;
// CodeInfos returns them and codes_gen.go holds the constants.
package hurl
