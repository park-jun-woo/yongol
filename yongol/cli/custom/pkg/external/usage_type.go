//ff:func feature=external type=util control=selection
//ff:what usageType — JSON 종류의 Usage Go 타입(integer → int64, number → float64, array → "[]any", object → map[string]any)
package external

// usageType is the Usage type of a JSON kind, the type the value has in
// the TANGDOWN context: string, int64, float64 (an int64 is taken too), bool,
// []any (quoted: YAML reads a bare [ as a list), map[string]any, any.
func usageType(kind string) string {
	switch kind {
	case "string":
		return "string"
	case "integer":
		return "int64"
	case "number":
		return "float64"
	case "boolean":
		return "bool"
	case "array":
		return `"[]any"`
	case "object":
		return "map[string]any"
	}
	return "any"
}
