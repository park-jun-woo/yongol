package hurl

// querySpecs lists the queries of Hurl 6.0.0 in the order hurl_core tries
// them (a keyword is matched as a prefix, so order matters).
var querySpecs = []keywordSpec{
	{name: "status"},
	{name: "url"},
	{name: "header", args: []parseFn[Value]{quotedValueStrict}},
	{name: "cookie"},
	{name: "body"},
	{name: "xpath", args: []parseFn[Value]{quotedValueStrict}},
	{name: "jsonpath", args: []parseFn[Value]{quotedValueStrict}},
	{name: "regex", args: []parseFn[Value]{regexValue}},
	{name: "variable", args: []parseFn[Value]{quotedValueStrict}},
	{name: "duration"},
	{name: "bytes"},
	{name: "sha256"},
	{name: "md5"},
	{name: "certificate", args: []parseFn[Value]{certificateField}},
}

// filterSpecs lists the filters of Hurl 6.0.0 in the order hurl_core
// tries them. decode, format and toDate take their string recoverably (a
// non-string ends the filter list); the other string arguments are strict.
var filterSpecs = []keywordSpec{
	{name: "count"},
	{name: "daysAfterNow"},
	{name: "daysBeforeNow"},
	{name: "decode", args: []parseFn[Value]{quotedValue}},
	{name: "format", args: []parseFn[Value]{quotedValue}},
	{name: "htmlUnescape"},
	{name: "htmlEscape"},
	{name: "jsonpath", args: []parseFn[Value]{quotedValueStrict}},
	{name: "nth", args: []parseFn[Value]{naturalValue}},
	{name: "regex", args: []parseFn[Value]{regexValue}},
	{name: "replace", args: []parseFn[Value]{regexValue, quotedValueStrict}},
	{name: "split", args: []parseFn[Value]{quotedValueStrict}},
	{name: "toFloat"},
	{name: "toInt"},
	{name: "toDate", args: []parseFn[Value]{quotedValue}},
	{name: "urlDecode"},
	{name: "urlEncode"},
	{name: "xpath", args: []parseFn[Value]{quotedValueStrict}},
}
