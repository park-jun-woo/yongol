package asyncapi

// fields lists, for each object of a server document, the keys yongol reads.
// Every other key is reported (AAV-004), never ignored. The schema entry is
// schemaKeywords.
var fields = map[string][]string{
	"document":        {"asyncapi", "info", "defaultContentType", "servers", "channels", "operations", "components"},
	"info":            {"title", "version", "description"},
	"server":          {"host", "protocol", "security"},
	"channel":         {"address", "messages"},
	"operation":       {"action", "channel", "messages", "reply"},
	"reply":           {"channel", "messages"},
	"message":         {"name", "title", "summary", "description", "contentType", "payload", "correlationId"},
	"correlationId":   {"location"},
	"components":      {"messages", "schemas", "securitySchemes"},
	"security scheme": {"type", "description", "scheme", "bearerFormat"},
	"API key scheme":  {"type", "description", "name", "in"},
}

// fieldAdvice says what to do instead of the keys authors reach for most.
var fieldAdvice = map[string]string{
	"server.pathname":       "Put the path in the channel address",
	"server.variables":      "Write the host out; the real port comes from manifest backend.ws",
	"channel.parameters":    "Use a fixed address and carry the value in the message payload",
	"channel.servers":       "Remove it: the document has one server and every channel is on it",
	"operation.security":    "Declare security on the server: a connection is authenticated once, when it opens",
	"operation.traits":      "Write the keys in the operation itself",
	"message.traits":        "Write the keys in the message itself",
	"message.headers":       "Carry the value in the payload: a WebSocket frame has no headers",
	"reply.address":         "Remove it: the reply goes back on the same connection",
	"schema.schemaFormat":   "Write the payload as a plain JSON Schema draft-07 object",
	"schema.schema":         "Write the payload as a plain JSON Schema draft-07 object",
	"schema.definitions":    "Move the schemas to components.schemas",
	"schema.$defs":          "Move the schemas to components.schemas",
	"schema.nullable":       `Write type: [string, "null"]`,
	"schema.discriminator":  "Give each message its own payload with a const property",
	"components.channels":   "Write the channel in the root channels",
	"components.operations": "Write the operation in the root operations",
	"components.servers":    "Write the server in the root servers",
}
