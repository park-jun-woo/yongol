//ff:type feature=tangdown type=model
//ff:what rules — 프로파일 단독 규칙 표(코드, 탐지 함수)
package tangdown

// rules is the single-document profile rule table (RULES.md; codes,
// summaries and legacy codes in codes.yaml). Every rule is a plain Go
// check: none needs exceptions, priorities or suppression. Retired codes
// (YGV-003, YGV-012, YGV-014, YGV-017, YGV-022, YGV-024, YGV-026, YGV-027, YGV-030,
// YGL-003) have no rule.
var rules = []rule{
	{CodeSubjectFile, tg01SubjectFile},
	{CodeSubjectForm, tg02SubjectForm},
	{CodeCertainty, tg05Certainty},
	{CodeSupersede, tg06Supersede},
	{CodeLevel, tg07Level},
	{CodeDefinition, tg08Definition},
	{CodeRequireType, tg09RequireType},
	{CodeRequireOpenAPI, tg35RequireOpenAPI},
	{CodeTick, tg10Internal},
	{CodeResourceEntry, tg11ResourceEntry},
	{CodeFlowEntry, tg13FlowEntry},
	{CodeTransitionForm, tg15TransitionForm},
	{CodeStateColumn, tg16StateColumn},
	{CodeHostAlias, tg20HostAlias},
	{CodeHostName, tg21HostName},
	{CodeSeePath, tg22SeePath},
	{CodeHostKind, tg23HostKind},
	{CodeCheckingGate, tg25CheckingGate},
	{CodeReservedName, tg33ReservedName},
	{CodeContextRoot, tg34ContextRoot},
	{CodeKebabKey, tg37KebabKey},
	{CodeFuncs, tg39TangineFuncs},
	{CodeRejectArgs, tg40RejectArgs},
	{CodeRejectStatus, tg41RejectStatus},
	{CodeStaleResponse, tgl02StaleResponse},
}

// Former profile identifiers for historical detector fixtures only.
const (
	CodeSubjectFile    = "YGV-001" // TANGDOWN document name (`D` of 이 문서는 `P` 의 `D` 이다) differs from its file name without .md
	CodeSubjectForm    = "YGV-002" // resource document name is not a snake_case table key, or flow document name is not a PascalCase op name
	CodeCertainty      = "YGV-005" // do statement has a certainty gate (확신 N% 이상이면), which the yongol profile does not allow
	CodeSupersede      = "YGV-006" // case has a supersede edge or chain (배제한다), which the OpenAPI profile does not allow
	CodeLevel          = "YGV-007" // case node has a report level clause (…를 보고하는), which the OpenAPI profile does not allow
	CodeDefinition     = "YGV-008" // tangdown:정의 has a struct, file-backed or typed (타입 …) definition; only plain constants and string lists allowed
	CodeRequireType    = "YGV-009" // required field (필수다) declares a type (타입 …); the yongol profile takes types from the SSOTs
	CodeTick           = "YGV-010" // tangdown:내부 trigger (발생 시 event or 매 … 마다 tick) is used; the yongol profile has no internal entries
	CodeResourceEntry  = "YGV-011" // resource document services/<table>.md has a tangdown:업무 endpoint (a tangdown:내부 trigger is YGV-010 in every document)
	CodeFlowEntry      = "YGV-013" // flow document with endpoints has not exactly one tangdown:업무 endpoint, or its endpoint is not named after the document (the op or handle)
	CodeTransitionForm = "YGV-015" // transition case "A → B" lacks exactly one general rule that is a from-state host rule (`state`.`IsCurrentState` {from: "A", current-state: 맥락["<row key>"]["<column>"]} or `expression`.`Equals` {value: 맥락["<row key>"]["<column>"], target: "A"})
	CodeStateColumn    = "YGV-016" // transition cases of one resource document test different state columns
	CodeHostAlias      = "YGV-018" // host function is referenced without a tangdown:참조 package alias, or a case node is not declared in tangdown:규칙
	CodeHostName       = "YGV-019" // host function name in `별칭`.`함수` is not an exported Go identifier
	CodeHostKind       = "YGV-021" // host function is a yongol/model function outside do, or used as two kinds
	CodeCheckingGate   = "YGV-023" // flow document use of a resource case (services package ..) is not a gate - a do condition `별칭`.`사안` 이 아니면 on a rejection, or a general rule of a gate case used that way - or a transition gate refuses with a code outside 400 and 409
	CodeReservedName   = "YGV-028" // definition is named after a reserved context root (current-claim, request, query, client, message)
	CodeContextRoot    = "YGV-029" // context path root is not current-claim, request, query, client, message, a row key or a do output key of the document
	CodeDuplicateDoc   = "YGV-031" // two TANGDOWN documents of the same kind (flow or resource) in different directories have the same document name
	CodeKebabKey       = "YGV-032" // context key, do argument or output name, or rule path step is not lower kebab-case
	CodeRequireOpenAPI = "YGV-035" // request or query is written as 필수다; the bridge always fills them and whether a request input is required is OpenAPI's
	CodeRejectArgs     = "YGV-040" // rejection (`error`.`Response`) lacks its code or message argument, or writes code as other than an integer or message as other than a string
	CodeRejectStatus   = "YGV-041" // rejection code literal is not a registered 4xx or 5xx HTTP status
	CodeUnreadOutput   = "YGL-001" // do output key is never read (no document of the package, no resource document and no response reads 맥락["key"])
	CodeStaleResponse  = "YGL-002" // response do reads a row key after a model do changed that row by its id without writing the result back
)
