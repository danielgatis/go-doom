//go:build doom

package assets

import _ "embed"

var WADName = "doom.wad"

//go:embed embed/wads/doom.wad
var WADData []byte
