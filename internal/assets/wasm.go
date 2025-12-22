package assets

import _ "embed"

//go:embed embed/wasm/doomgeneric.wasm
var WASMData []byte
