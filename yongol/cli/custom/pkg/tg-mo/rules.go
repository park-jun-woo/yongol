package tgmo

// rules is the rule table: each rule's code constant and detector, nothing
// else. Everything else known about a rule (summary, legacy names, why,
// basis) is in its codes.yaml entry; the level follows the code letter.
var rules = []rule{
	{ID: CodeTGMOV001, Detect: tgmov001UnknownQuery},
	{ID: CodeTGMOV002, Detect: tgmov002UnknownArgument},
	{ID: CodeTGMOV003, Detect: tgmov003MissingParameter},
	{ID: CodeTGMOV004, Detect: tgmov004SingleParameter},
	{ID: CodeTGMOV005, Detect: tgmov005ExecOutput},
	{ID: CodeTGMOV006, Detect: tgmov006UnknownResultKey},
	{ID: CodeTGMOV007, Detect: tgmov007NoOutput},
	{ID: CodeTGMOV009, Detect: tgmov009UnjudgedResult},
	{ID: CodeTGMOV010, Detect: tgmov010KindMismatch},
	{ID: CodeTGMOV011, Detect: tgmov011StateLiteral},
	{ID: CodeTGMOV012, Detect: tgmov012MFAQuery},
	{ID: CodeTGMOL001, Detect: tgmol001UnjudgedStateWrite},
}
