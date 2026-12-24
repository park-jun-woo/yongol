package cli_test

// goodFrontend is an STML frontend directory that stml.ParseDir and
// stml.Check accept with no diagnostic, as relative path → content: one
// page drawing one component with its contract.
var goodFrontend = map[string]string{
	"index.html":               "<main data-route=\"/\">\n  <section data-component=\"greeting\" data-in='{name: ctx[\"query\"][\"name\"]}'></section>\n</main>\n",
	"components/greeting.yaml": "props:\n  name: {type: string}\n",
	"components/greeting.tsx":  "export function Greeting() { return null }\n",
}
