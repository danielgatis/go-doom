//go:build doom2

package assets

import _ "embed"

var WADName = "doom2.wad"

//go:embed embed/wads/doom2.wad
var WADData []byte
