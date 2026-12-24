// Code generated from codes.yaml by diagnostic.GenerateCodes. DO NOT EDIT.

package tangdown

// Diagnostic codes, generated from codes.yaml: the single source of each
// code's summary, legacy names, explanation and examples (yongl <ssot> codes,
// yongl explain <code>). The level follows the kind letter (CodeLevel).
const (
	CodeRead             = "YGP-001" // file or directory under yongol/services cannot be read
	CodeLayout           = "YGP-002" // TANGDOWN Markdown must be under the app services/ directory at any depth
	CodeNotTangdown      = "YGP-003" // .md file under services/ has no `## tangdown:` section header (README or notes in services/)
	CodeTangdownCodec    = "YGP-004" // TANGDOWN document is not encoded: manifest.yaml backend.tangdown is not ko or en, or the tangdown codec failed without a coded diagnostic
	CodeSeePath          = "YGV-020" // relative TANGDOWN reference points outside the app services/ directory
	CodeOpDocument       = "YGV-033" // features operations, topic handles or diagnostic declarations disagree with their TANGDOWN workflows
	CodeFuncs            = "YGV-034" // called package does not exist, or the called host function is not in its package's Funcs registry, or its kind or do argument and output names do not match the entry (R2)
	CodeHandlerRoot      = "YGV-036" // handler endpoint reads request, query, current-claim or client, or an operation endpoint reads message
	CodeHandlerResponse  = "YGV-037" // handler endpoint writes a response (a do of tangstd response, or an output to 맥락["response"])
	CodeMessageField     = "YGV-038" // handler reads 맥락["message"]["x"] where x is not a field of its topic's message in features
	CodePublishSpec      = "YGV-039" // queue Publish do of an operation document does not match the op's features publish (topic not a string literal or not listed, a listed topic never published, or payload keys differ from the message fields)
	CodeStateEdges       = "YGV-042" // transition cases of the resource documents and the features states of a table differ (a transition that is no features edge or names an undeclared state, or a features edge without its transition case)
	CodeUnusedTransition = "YGL-004" // transition case of a resource document is judged by no op or handler
	CodeDroppedOutput    = "YGL-005" // do of a user code function whose Funcs Usage has out: names writes no output, so the result is thrown away
	CodeUnusedCase       = "YGL-006" // case of a resource document that is not a transition (a permission or other shared judgment) is judged by no op or handler
)
