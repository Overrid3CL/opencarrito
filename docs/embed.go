// Package docs embeds documentation artifacts that the binary serves.
package docs

import _ "embed"

// OpenAPI is the OpenAPI 3.1 contract of the public API (served at
// GET /api/v1/openapi.yaml).
//
//go:embed openapi.yaml
var OpenAPI []byte
