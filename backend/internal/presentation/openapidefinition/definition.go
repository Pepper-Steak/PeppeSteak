// Package openapidefinition embeds the generated API document for HTTP request validation.
package openapidefinition

import _ "embed"

//go:embed openapi.yaml
var definition string

// Document returns the generated OpenAPI document.
func Document() []byte {
	return []byte(definition)
}
