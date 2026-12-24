//ff:type feature=hurl type=parser
//ff:what errKind — 파싱 오류 종류(hurl_core 6.0.0 ParseErrorKind 중 파서가 내는 것)
package hurl

// errKind is the kind of a parse error. Each one mirrors a ParseErrorKind
// of hurl_core 6.0.0 that its parser can raise.
type errKind int

// Parse error kinds.
const (
	errDuplicateSection errKind = iota
	errEscapeChar
	errExpecting
	errFileContentType
	errFilename
	errGraphQLVariables
	errHexDigit
	errInvalidCookieAttribute
	errInvalidDurationUnit
	errInvalidOption
	errJSONTrailingComma
	errJSONExpectingElement
	errJSONEmptyElement
	errMethod
	errMultilineAttribute
	errOddNumberOfHexDigits
	errPredicate
	errPredicateValue
	errRegexExpr
	errRequestSectionName
	errResponseSectionName
	errSpace
	errStatus
	errTemplateVariable
	errUnicode
	errVariable
	errVersion
	errXML
)
