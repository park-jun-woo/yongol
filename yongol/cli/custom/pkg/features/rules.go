package features

// rules is the single-file rule table: the code and adapter of every
// FTV-* (check) and FTL-* (lint) rule. The level comes from the code's
// kind letter; summaries, legacy IDs and explanations are in codes.yaml.
// RULES.md gives the design reasons. The lock codes (FTV-020..023) are
// reported by VerifyLock, not by this table.
var rules = []rule{
	{ID: CodeFTV001, Findings: ft01DuplicateOp},
	{ID: CodeFTV002, Findings: ft02DuplicateRoute},
	{ID: CodeFTV003, Findings: ft04OpPascalCase},
	{ID: CodeFTV004, Findings: ft05PathFormat},
	{ID: CodeFTV005, Findings: ft06DuplicateFeatureID},
	{ID: CodeFTV006, Findings: ft07FeatureIDFormat},
	{ID: CodeFTV007, Findings: ft08FeatureWithoutOps},
	{ID: CodeFTV008, Findings: ft09Required},
	{ID: CodeFTV009, Findings: ft10HasManyRef},
	{ID: CodeFTV010, Findings: ft11BelongsToRef},
	{ID: CodeFTV011, Findings: ft12HasManyPair},
	{ID: CodeFTV012, Findings: ft13DataTableRef},
	{ID: CodeFTV013, Findings: ft14NoFeatures},
	{ID: CodeFTV014, Findings: ft15CRUDValue},
	{ID: CodeFTV015, Findings: ft18TableKeyFormat},
	{ID: CodeFTV016, Findings: ft19DuplicateItem},
	{ID: CodeFTV017, Findings: ft20DuplicateTableName},
	{ID: CodeFTL001, Findings: ft21DuplicateFeatureName},
	{ID: CodeFTL002, Findings: ft22BelongsToPair},
	{ID: CodeFTL003, Findings: ft23UnusedTable},
	{ID: CodeFTL004, Findings: ft24PlaceholderName},
	{ID: CodeFTL005, Findings: ft25GetWrites},
	{ID: CodeFTV018, Findings: ft26UndefinedNextState},
	{ID: CodeFTV019, Findings: ft27SelfTransition},
	{ID: CodeFTL006, Findings: ft28UnreachableState},
	{ID: CodeFTL007, Findings: ft29SingleState},
	{ID: CodeFTV024, Findings: ft34TransactionTrue},
	{ID: CodeFTL010, Findings: ft35TransactionNoWrites},
	{ID: CodeFTV025, Findings: ft37HandlePrefix},
	{ID: CodeFTV026, Findings: ft38HandleUnique},
	{ID: CodeFTV027, Findings: ft39MessageType},
	{ID: CodeFTV028, Findings: ft40MessageMismatch},
	{ID: CodeFTV029, Findings: ft41TopicCounterpart},
	{ID: CodeFTV030, Findings: ft42PublishInTransaction},
	{ID: CodeFTV031, Findings: ft43PathList},
}
