//ff:type feature=stoa type=model
//ff:what rules — STML ↔ OpenAPI 규칙 목록(코드 → 검출 함수). 은퇴한 STOAV-001~009·STOAL-001~004는 없다
package stoa

// rules pairs each live code of codes.yaml with its detector, in code
// order. The retired codes STOAV-001..009 and STOAL-001..004 (the old
// STML vocabulary) have no detector.
var rules = []rule{
	{ID: CodeSTOAV010, Detect: stoav010OpNotInOpenAPI},
	{ID: CodeSTOAV011, Detect: stoav011FetchNotGET},
	{ID: CodeSTOAV012, Detect: stoav012ActionGET},
	{ID: CodeSTOAV013, Detect: stoav013UnknownArg},
	{ID: CodeSTOAV014, Detect: stoav014MissingParam},
	{ID: CodeSTOAV015, Detect: stoav015RequiredFieldMissing},
	{ID: CodeSTOAV016, Detect: stoav016EventFieldNotInBody},
	{ID: CodeSTOAV017, Detect: stoav017ResultNotInResponse},
	{ID: CodeSTOAV018, Detect: stoav018ArgType},
	{ID: CodeSTOAV019, Detect: stoav019PropType},
	{ID: CodeSTOAV020, Detect: stoav020RefNotInOpenAPI},
	{ID: CodeSTOAV021, Detect: stoav021ActionNoRedirect},
}
