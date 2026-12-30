package branding

import _ "embed"

// ICNS contains the padded macOS artwork at standard and Retina resolutions.
//
//go:embed icon.icns
var ICNS []byte
