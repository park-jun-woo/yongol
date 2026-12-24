package hurl

// requestSectionKinds maps every request section name of Hurl 6.0.0 to its
// kind.
var requestSectionKinds = map[string]SectionKind{
	"QueryStringParams": SectionQuery,
	"Query":             SectionQuery,
	"FormParams":        SectionForm,
	"Form":              SectionForm,
	"MultipartFormData": SectionMultipart,
	"Multipart":         SectionMultipart,
	"Cookies":           SectionCookies,
	"BasicAuth":         SectionBasicAuth,
	"Options":           SectionOptions,
}

// responseSectionKinds maps every response section name to its kind.
var responseSectionKinds = map[string]SectionKind{
	"Captures": SectionCaptures,
	"Asserts":  SectionAsserts,
}
