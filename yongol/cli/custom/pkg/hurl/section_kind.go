//ff:type feature=hurl type=model
//ff:what SectionKind — 구역 종류(별칭 [Query]·[QueryStringParams] 등을 하나로)
package hurl

// SectionKind is the kind of a section, with the short and long spellings
// of one section ([Query] and [QueryStringParams], ...) folded together.
type SectionKind string

// Section kinds. The first six are request sections, the last two response
// sections.
const (
	SectionQuery     SectionKind = "query"     // [QueryStringParams], [Query]
	SectionForm      SectionKind = "form"      // [FormParams], [Form]
	SectionMultipart SectionKind = "multipart" // [MultipartFormData], [Multipart]
	SectionCookies   SectionKind = "cookies"   // [Cookies]
	SectionBasicAuth SectionKind = "basicauth" // [BasicAuth]
	SectionOptions   SectionKind = "options"   // [Options]
	SectionCaptures  SectionKind = "captures"  // [Captures]
	SectionAsserts   SectionKind = "asserts"   // [Asserts]
)
