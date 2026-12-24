package asyncapi

// schemaKeywords are the keywords of a payload schema yongol accepts: JSON
// Schema draft-07 and the documentation keys of the AsyncAPI Schema Object.
// Left out are $id, $schema and definitions, which would change or escape
// how $ref resolves, and discriminator, which nothing here acts on.
var schemaKeywords = map[string]keywordKind{
	"$ref": dataKeyword, "$comment": dataKeyword, "title": dataKeyword, "description": dataKeyword,
	"default": dataKeyword, "examples": dataKeyword, "readOnly": dataKeyword, "writeOnly": dataKeyword,
	"deprecated": dataKeyword, "externalDocs": dataKeyword,
	"type": dataKeyword, "enum": dataKeyword, "const": dataKeyword, "format": dataKeyword,
	"contentMediaType": dataKeyword, "contentEncoding": dataKeyword,
	"multipleOf": dataKeyword, "maximum": dataKeyword, "exclusiveMaximum": dataKeyword, "minimum": dataKeyword, "exclusiveMinimum": dataKeyword,
	"maxLength": dataKeyword, "minLength": dataKeyword, "pattern": dataKeyword,
	"maxItems": dataKeyword, "minItems": dataKeyword, "uniqueItems": dataKeyword,
	"maxProperties": dataKeyword, "minProperties": dataKeyword, "required": dataKeyword,
	"items": schemaKeyword, "additionalItems": schemaKeyword, "contains": schemaKeyword,
	"additionalProperties": schemaKeyword, "propertyNames": schemaKeyword,
	"allOf": schemaKeyword, "anyOf": schemaKeyword, "oneOf": schemaKeyword, "not": schemaKeyword,
	"if": schemaKeyword, "then": schemaKeyword, "else": schemaKeyword,
	"properties": mapKeyword, "patternProperties": mapKeyword, "dependencies": mapKeyword,
}

// sameValueKeywords apply their schemas to the very value the schema itself
// describes, so a $ref back through them never ends.
var sameValueKeywords = []string{"allOf", "anyOf", "oneOf", "not", "if", "then", "else", "dependencies"}
