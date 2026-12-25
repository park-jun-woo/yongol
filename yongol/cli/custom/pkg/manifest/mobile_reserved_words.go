package manifest

// mobileReservedWords holds the lower-case reserved words of Kotlin (hard
// keywords), Java (the Android build generates Java in the package) and
// Swift (keywords of declarations, statements and expressions): none can be a part
// of mobile.application_id.
var mobileReservedWords = map[string]bool{
	"abstract": true, "as": true, "assert": true, "associatedtype": true, "await": true,
	"boolean": true, "break": true, "byte": true, "case": true, "catch": true,
	"char": true, "class": true, "const": true, "continue": true, "default": true,
	"defer": true, "deinit": true, "do": true, "double": true, "else": true,
	"enum": true, "extends": true, "extension": true, "fallthrough": true, "false": true,
	"fileprivate": true, "final": true, "finally": true, "float": true, "for": true,
	"fun": true, "func": true, "goto": true, "guard": true, "if": true,
	"implements": true, "import": true, "in": true, "init": true, "inout": true,
	"instanceof": true, "int": true, "interface": true, "internal": true, "is": true,
	"let": true, "long": true, "native": true, "new": true, "nil": true,
	"null": true, "object": true, "open": true, "operator": true, "package": true,
	"precedencegroup": true, "private": true, "protected": true, "protocol": true, "public": true,
	"repeat": true, "rethrows": true, "return": true, "self": true, "short": true,
	"static": true, "strictfp": true, "struct": true, "subscript": true, "super": true,
	"switch": true, "synchronized": true, "this": true, "throw": true, "throws": true,
	"transient": true, "true": true, "try": true, "typealias": true, "typeof": true,
	"val": true, "var": true, "void": true, "volatile": true, "when": true,
	"where": true, "while": true,
}
