package hurl

var (
	validMethods  = []string{"GET", "HEAD", "POST", "PUT", "DELETE", "CONNECT", "OPTIONS", "TRACE", "PATCH"}
	validOptions  = []string{"aws-sigv4", "cacert", "cert", "compressed", "connect-to", "delay", "insecure", "http1.0", "http1.1", "http2", "http3", "ipv4", "ipv6", "key", "location", "max-redirs", "output", "path-as-is", "proxy", "resolve", "retry", "retry-interval", "skip", "unix-socket", "variable", "verbose", "very-verbose"}
	validReqSects = []string{"QueryStringParams", "FormParams", "MultipartFormData", "Cookies", "Options"}
)

// errTexts holds the message wording of every error kind (hurl_core 6.0.0
// parser/error.rs; the option and section lists are Hurl's own, not
// complete).
var errTexts = map[errKind]errText{
	errDuplicateSection:       {desc: "Parsing section", fixme: "the section is already defined"},
	errEscapeChar:             {desc: "Parsing escape character", fixme: "the escaping sequence is not valid"},
	errExpecting:              {desc: "Parsing literal", fixme: "expecting '%s'"},
	errFileContentType:        {desc: "Parsing file content type", fixme: "expecting a content type"},
	errFilename:               {desc: "Parsing filename", fixme: "expecting a filename"},
	errGraphQLVariables:       {desc: "Parsing GraphQL variables", fixme: "GraphQL variables is not a valid JSON object"},
	errHexDigit:               {desc: "Parsing hexadecimal number", fixme: "expecting a valid hexadecimal number"},
	errInvalidCookieAttribute: {desc: "Parsing cookie attribute", fixme: "the cookie attribute is not valid"},
	errInvalidDurationUnit:    {desc: "Parsing duration", fixme: "the duration unit is not valid.", valid: []string{"ms", "s"}, dflt: "Valid values are ms, s"},
	errInvalidOption:          {desc: "Parsing option", fixme: "the option name is not valid.", valid: validOptions, dflt: "Valid values are " + joinComma(validOptions)},
	errJSONTrailingComma:      {desc: "Parsing JSON", fixme: "trailing comma is not allowed"},
	errJSONExpectingElement:   {desc: "Parsing JSON", fixme: "expecting a boolean, number, string, array, object or null"},
	errJSONEmptyElement:       {desc: "Parsing JSON", fixme: "expecting an element; found empty element instead"},
	errMethod:                 {desc: "Parsing method", fixme: "the HTTP method <%s> is not valid.", valid: validMethods, dflt: "Valid values are " + joinComma(validMethods)},
	errMultilineAttribute:     {desc: "Parsing multiline", fixme: "Invalid attribute %s"},
	errOddNumberOfHexDigits:   {desc: "Parsing hex bytearray", fixme: "expecting an even number of hex digits"},
	errPredicate:              {desc: "Parsing predicate", fixme: "expecting a predicate"},
	errPredicateValue:         {desc: "Parsing predicate value", fixme: "invalid predicate value"},
	errRegexExpr:              {desc: "Parsing regex", fixme: "invalid Regex expression: %s"},
	errRequestSectionName:     {desc: "Parsing request section name", fixme: "the section is not valid.", valid: validReqSects, dflt: "Valid values are " + joinComma(validReqSects)},
	errResponseSectionName:    {desc: "Parsing response section name", fixme: "the section is not valid.", valid: []string{"Captures", "Asserts"}, dflt: "Valid values are Captures or Asserts"},
	errSpace:                  {desc: "Parsing space", fixme: "expecting a space"},
	errStatus:                 {desc: "Parsing status code", fixme: "HTTP status code is not valid"},
	errTemplateVariable:       {desc: "Parsing template variable", fixme: "expecting a variable"},
	errUnicode:                {desc: "Parsing unicode literal", fixme: "Invalid unicode literal"},
	errVariable:               {desc: "Parsing variable", fixme: "%s"},
	errVersion:                {desc: "Parsing version", fixme: "HTTP version must be HTTP, HTTP/1.0, HTTP/1.1 or HTTP/2"},
	errXML:                    {desc: "Parsing XML", fixme: "invalid XML"},
}
