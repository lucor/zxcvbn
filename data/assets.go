// Package data contains the embedded dictionaries and keyboard graphs.
package data

import "embed"

// Assets contains the JSON files used by the matchers.
//
//go:embed data/*.json
var Assets embed.FS
