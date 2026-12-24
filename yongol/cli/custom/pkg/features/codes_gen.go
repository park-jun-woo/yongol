// Code generated from codes.yaml by diagnostic.GenerateCodes. DO NOT EDIT.

package features

// Diagnostic codes, generated from codes.yaml: the single source of each
// code's summary, legacy names, explanation and examples (yongl <ssot> codes,
// yongl explain <code>). The level follows the kind letter (CodeLevel).
const (
	CodeRead           = "FTP-001" // features catalog is missing, or the catalog file or .yongol exists but cannot be read
	CodeSyntax         = "FTP-002" // features catalog file or .yongol is not valid YAML (syntax error at the reported line)
	CodeUnknownKey     = "FTP-003" // features catalog file or .yongol has a key the schema does not define at that place
	CodeType           = "FTP-004" // value or key in features catalog file or .yongol has a YAML type other than the schema wants
	CodeDuplicate      = "FTP-005" // key appears twice in one mapping, or a table is defined in two files of the features catalog
	CodeMultiDoc       = "FTP-006" // features catalog file or .yongol holds more than one YAML document ("---" separator)
	CodeMergeKey       = "FTP-007" // features catalog file or .yongol uses the YAML merge key "<<"
	CodeStatesList     = "FTP-008" // tables.<table>.states in features catalog is the old list form, not a map of state to next states
	CodeFolderEmpty    = "FTP-009" // features folder and its subfolders contain no .yaml file, so there is no catalog to read
	CodeFileExt        = "FTP-010" // features catalog file (PATH or the file manifest.yaml features names) does not end in .yaml
	CodeFolderManifest = "FTP-011" // features folder or one of its subfolders contains a manifest.yaml
	CodeFolderStray    = "FTP-012" // features folder contains a file that is neither a .yaml catalog file nor an ignored .md file
	CodeFTV001         = "FTV-001" // op id is used by two ops in the features catalog
	CodeFTV002         = "FTV-002" // two ops in features catalog have the same method and route (path variable names ignored)
	CodeFTV003         = "FTV-003" // op id in features catalog is not PascalCase (upper-case letter, then letters and digits)
	CodeFTV004         = "FTV-004" // op path in features catalog is not "METHOD /route" (bad method, route segment or path variable)
	CodeFTV005         = "FTV-005" // feature id is used by two features in the features catalog
	CodeFTV006         = "FTV-006" // feature id in features catalog is not snake_case (lower-case letter, then a-z, 0-9, _)
	CodeFTV007         = "FTV-007" // feature in features catalog has no ops and no topics
	CodeFTV008         = "FTV-008" // required feature, op, diagnostic, topic, table or list value is missing or invalid
	CodeFTV009         = "FTV-009" // tables.<table>.has_many names a table that is not under tables in features catalog
	CodeFTV010         = "FTV-010" // tables.<table>.belongs_to names a table that is not under tables in features catalog
	CodeFTV011         = "FTV-011" // has_many in features catalog names a child table whose belongs_to does not name the parent
	CodeFTV012         = "FTV-012" // op data in features catalog names a table that is not under tables
	CodeFTV013         = "FTV-013" // features catalog has no features (features key missing or empty)
	CodeFTV014         = "FTV-014" // op data value in features catalog is not one or more of C, R, U, D, each once and in that order
	CodeFTV015         = "FTV-015" // table key under tables in features catalog is not snake_case
	CodeFTV016         = "FTV-016" // a related table, next state or operation diagnostic code occurs twice in its list
	CodeFTV017         = "FTV-017" // table display name (tables.<table>.name) is used by two tables in features catalog
	CodeFTV018         = "FTV-018" // next state under tables.<table>.states is not a state key declared for that table
	CodeFTV019         = "FTV-019" // state under tables.<table>.states lists itself as one of its next states
	CodeLockChanged    = "FTV-020" // feature in features catalog has changed since its hash was approved in .yongol
	CodeLockUnapproved = "FTV-021" // feature in features catalog has no approved hash in .yongol (or there is no .yongol)
	CodeLockRemoved    = "FTV-022" // .yongol approves a feature id that the features catalog no longer has
	CodeLockTables     = "FTV-023" // a table no feature uses was added, removed or changed since the features catalog was approved
	CodeFTV024         = "FTV-024" // op in features catalog writes transaction: true (a transaction is automatic; only the exception false is written)
	CodeFTV025         = "FTV-025" // topic handle in features catalog is not On followed by a PascalCase name
	CodeFTV026         = "FTV-026" // topic handle in features catalog is already used as an op or as another handle
	CodeFTV027         = "FTV-027" // message field of a publish or topic in features catalog has a type other than string, int64, int32, bool or uuid
	CodeFTV028         = "FTV-028" // op publish message and topic subscription message of the same topic differ in fields or types
	CodeFTV029         = "FTV-029" // op publishes a topic no feature subscribes to, or a feature subscribes to a topic no op publishes
	CodeFTV030         = "FTV-030" // op publishes and its data writes (C, U or D) while it keeps the automatic transaction
	CodeFTV031         = "FTV-031" // op in features catalog lists its paths although the project declares one contract, the list has fewer than two paths, or two of them are for the same contract
	CodeFTL001         = "FTL-001" // feature name is used by two features in the features catalog
	CodeFTL002         = "FTL-002" // belongs_to in features catalog names a parent table whose has_many does not name the child
	CodeFTL003         = "FTL-003" // table under tables in features catalog is not named in the data of any op
	CodeFTL004         = "FTL-004" // table display name (tables.<table>.name) in features catalog equals its DDL table key
	CodeFTL005         = "FTL-005" // GET op in features catalog has C, U or D in its data, so it writes a table
	CodeFTL006         = "FTL-006" // state under tables.<table>.states cannot be reached from the initial (first) state
	CodeFTL007         = "FTL-007" // tables.<table>.states in features catalog declares only one state, so the status never changes
	CodeFileEmpty      = "FTL-009" // file in a features folder is empty or declares no table and no feature
	CodeFTL010         = "FTL-010" // op in features catalog writes transaction: false but its data has no C, U or D, so it opens no transaction anyway
)
