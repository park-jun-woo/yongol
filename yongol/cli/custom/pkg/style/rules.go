package style

// rules are the single-SSOT rules of style.css, in ID order. codes.yaml
// holds their summaries and legacy codes; the level follows the kind
// letter of the ID. Every one is plain Go.
var rules = []rule{
	{CodeCSV001, style01SharedImport},
	{CodeCSV002, style04TokenName},
	{CodeCSV003, style05TokenValue},
	{CodeCSV004, style06DuplicateToken},
	{CodeCSV005, style08MixedUnits},
	{CodeCSV006, style09BreakpointOrder},
	{CodeCSL002, style10ScaleOrder},
	{CodeCSV007, style11ComponentName},
	{CodeCSV008, style12DuplicateComponent},
	{CodeCSV009, style13Arbitrary},
	{CodeCSL003, style14DuplicateUtility},
	{CodeCSL004, style15Contrast},
	{CodeCSL005, style16ColorReset},
	{CodeCSL006, style18DarkUnused},
}
